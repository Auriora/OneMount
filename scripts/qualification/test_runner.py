"""Offline-only checks for the supervisor. Run in the private Docker builder."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest
from unittest import mock

import runner
from rehearsal import Fixture, profile


def interrupted(conn, adapter, cfg, start):
    os._exit(7)


def skipped(conn, adapter, cfg, start):
    conn.send(("begin", 1))


def blocked(conn, adapter, cfg, start):
    os.setsid()
    conn.send(("begin", 0, None))
    time.sleep(10)


def no_ack(conn, adapter, cfg, start):
    conn.send(("begin", 0, None))
    conn.send(("verified", 0, ""))


def lost_heartbeat(conn, adapter, cfg, start):
    os.setsid()
    conn.send(("begin", 0, None))
    time.sleep(0.35)
    conn.send(("end",))


class SlowSample(Fixture):
    def sample(self):
        time.sleep(0.25)
        return super().sample()


class TestObserver(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.run_dir = self.root/"evidence"
        self.cfg = profile(self.root)

    def rejected(self, reason, worker=runner.work, factory=Fixture):
        notice = self.root/"notice"
        notify = self.root/"notify"
        notify.write_text('#!/bin/sh\nprintf "%s %s" "$1" "$2" >"$(dirname "$0")/notice"\n')
        notify.chmod(0o700)
        self.cfg["alert"] = str(notify)
        self.assertEqual(runner.run(self.cfg, self.run_dir, factory, worker), 1)
        self.assertEqual((self.run_dir/"ALERT").read_text().strip(), reason)
        self.assertEqual(notice.read_text(), "offline " + reason)
        records = [json.loads(x) for x in (self.run_dir/"events.jsonl").read_text().splitlines()]
        self.assertEqual(records[-1]["event"], "alert")
        self.assertNotIn("complete", [entry["event"] for entry in records])

    def test_silent_reversion_on_both_paths(self):
        self.cfg["inject"] = "stale"
        self.rejected("stale-generation")
        self.assertEqual((self.root/"mounted/probe.docx").read_bytes(),
                         (self.root/"service/docx").read_bytes())

    def test_remote_mismatch(self):
        self.cfg["inject"] = "cloud"
        self.rejected("cloud-mismatch")

    def test_missing_heartbeat(self):
        self.cfg["beat"] = 0.1
        self.rejected("heartbeat-gap", lost_heartbeat, SlowSample)

    def test_interrupted_scheduler(self):
        self.rejected("scheduler-exit", interrupted)

    def test_skip(self):
        self.rejected("missing-or-duplicate", skipped)

    def test_ack_required(self):
        self.rejected("missing-ack", no_ack)

    def test_deadline(self):
        self.cfg["operation_seconds"] = 0.1
        self.rejected("scheduler-timeout", blocked)

    def test_plain_directory_refused(self):
        self.cfg.update(mount=str(self.root), workspace="om-test-plain")
        self.rejected("mount-lost", factory=runner.Attached)

    def test_wrong_identity(self):
        attached = runner.Attached.__new__(runner.Attached)
        attached.root = self.root
        attached.workspace = self.root
        attached.mount = "1"
        attached.sample = lambda: {}
        attached.c = {"identity_sha256": runner.digest(b"right")}
        attached.call = lambda operation: b"wrong"
        with mock.patch.object(runner, "mount_id", return_value="1"):
            with self.assertRaisesRegex(runner.Rejected, "wrong-account"):
                attached.guard()

    def test_host_rss_boundaries(self):
        attached = runner.Attached.__new__(runner.Attached)
        attached.c = dict(idle_rss_kib=80, drain_rss_kib=96, growth_kib=16)
        attached.baseline = None
        attached.call = lambda operation: b'{"pending":0,"workers_busy":0}'
        attached.sample = lambda: {"rss_kib": rss}
        rss = 80
        self.assertEqual(attached.idle(), rss)
        self.assertEqual(attached.drain(), rss)
        rss = 96
        with self.assertRaisesRegex(runner.Rejected, "idle-rss-limit"):
            attached.idle()
        self.assertEqual(attached.drain(), rss)
        rss = 97
        with self.assertRaisesRegex(runner.Rejected, "rss-limit"):
            attached.drain()
        attached.baseline = 50
        rss = 67
        with self.assertRaisesRegex(runner.Rejected, "rss-growth"):
            attached.drain()
        rss = 0
        with self.assertRaisesRegex(runner.Rejected, "rss-limit"):
            attached.drain()

    def test_idle_sampling_follows_the_daily_schedule(self):
        class ProfileFixture(Fixture):
            def idle(self):
                return 51200

        # Exercise the window branch with a compressed test clock. The CLI
        # never lets an attached run override its elapsed-time requirement.
        self.cfg["mode"] = "window"
        self.assertEqual(runner.run(self.cfg, self.run_dir, ProfileFixture), 0)
        events = (self.run_dir/"events.jsonl").read_text().splitlines()
        readings = [json.loads(line) for line in events if '"idle_rss_kib":51200' in line]
        self.assertEqual([x["day"] for x in readings], list(range(1, 9)))
        self.assertEqual(readings[-1]["kind"], "final")
        self.assertFalse(runner.export_summary(self.run_dir)["finished"])

    def test_operator_stop(self):
        def stop(conn, adapter, cfg, start):
            os.setsid()
            subprocess.run([sys.executable, runner.__file__, "stop", str(self.run_dir)], check=True)
            time.sleep(10)
        self.rejected("operator-stop", stop)

    def test_complete_rehearsal_and_export(self):
        self.assertEqual(runner.run(self.cfg, self.run_dir, Fixture), 0)
        self.assertEqual(self.run_dir.stat().st_mode & 0o777, 0o700)
        log = self.run_dir/"events.jsonl"
        events = [json.loads(line) for line in log.read_text().splitlines()]
        verified = [x for x in events if x["event"] == "verified"]
        self.assertEqual([(x["day"]-1, x["slot"]-1, x["kind"], x["case"]) for x in verified],
                         list(runner.schedule()))
        self.assertEqual(len([x for x in events if x["event"] == "ack"]), 112)
        self.assertEqual(len([x for x in verified if x["kind"] == "drain"]), 7)
        self.assertEqual(len([x for x in verified if x["kind"] == "final"]), 2)
        self.assertNotIn(str(self.root), log.read_text())
        result = subprocess.check_output([sys.executable, runner.__file__, "export", str(self.run_dir)])
        self.assertEqual(json.loads(result)["saves"], 112)
        log.write_text("".join(json.dumps(e)+"\n" for e in events if e["event"] != "ack"))
        with self.assertRaisesRegex(runner.Rejected, "missing-ack"):
            runner.export_summary(self.run_dir)
        with self.assertRaises(FileExistsError):
            runner.run(self.cfg, self.run_dir, Fixture)
