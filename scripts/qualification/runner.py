#!/usr/bin/env python3
"""Linux persistent mount observer and bounded qualification scheduler."""
import argparse
import hashlib
import io
import json
import multiprocessing as mp
import os
from pathlib import Path
import re
import signal
import subprocess
import sys
import time
import zipfile
from datetime import datetime, timezone
from xml.etree import ElementTree

FORMATS = ("docx", "xlsx")
CASES = (
    "baseline replacement directory-details multi-chunk",
    "offline reconnect renewal isolation",
    "memory swap saturation drain",
    "conditional-conflict final-chunk-conflict",
    "lost-response checkpoint-expiry chunk-retry throttle",
    "disk-refusal editor-exit daemon-exit recovery",
    "repeat-pressure reconcile",
)
DAY = 86400


def elapsed_clock():
    # Include suspended time so an overnight suspend invalidates the run.
    return time.clock_gettime(time.CLOCK_BOOTTIME)


class Rejected(Exception):
    """Only fixed reason codes may enter the public summary."""


def check(condition, reason):
    if not condition:
        raise Rejected(reason)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def schedule(mode="rehearsal"):
    if mode == "smoke":
        for ext in FORMATS:
            yield 0, 0, "save", ext
        for case in ("offline", "reconnect"):
            yield 0, 0, "fault", case
        yield 0, 0, "drain", "resources"
        return
    if mode in ("fixture-docx", "fixture-xlsx"):
        yield 0, 0, "save", mode.split("-")[1]
        return
    for day, cases in enumerate(CASES):
        for slot in range(8):
            for ext in FORMATS:
                yield day, slot, "save", ext
            if slot == 1:
                for case in cases.split():
                    yield day, slot, "fault", case
        yield day, 8, "drain", "resources"
    for ext in FORMATS:
        yield 7, 0, "final", ext


def mount_id(path):
    # A remount at the same path must not silently reset the observation.
    resolved = str(path)
    for line in Path("/proc/self/mountinfo").read_text().splitlines():
        left, right = line.split(" - ", 1)
        fields = left.split()
        name = re.sub(r"\\([0-7]{3})", lambda m: chr(int(m[1], 8)), fields[4])
        if name == resolved and right.split()[0].startswith("fuse."):
            return fields[0]
    raise Rejected("mount-lost")


def resources(pid):
    proc = Path("/proc") / str(pid)
    # Start ticks distinguish PID reuse, including a fast daemon restart.
    ticks = (proc / "stat").read_text().rsplit(")", 1)[1].split()[19]
    status = (proc / "status").read_text()

    def kib(name):
        return int(re.search(rf"^{name}:\s+(\d+)", status, re.M)[1])

    return ticks, {"rss_kib": kib("VmRSS"), "swap_kib": kib("VmSwap")}


def office_text(data, ext):
    with zipfile.ZipFile(io.BytesIO(data)) as archive:
        parts = ("word/document.xml",) if ext == "docx" else (
            "xl/sharedStrings.xml", "xl/worksheets/sheet1.xml")
        return " ".join("".join(ElementTree.fromstring(archive.read(x)).itertext())
                        for x in parts if x in archive.namelist())


def invoke(argv, timeout, cwd=None):
    """No shell interpolation, inherited output or diagnostic text in evidence."""
    child = subprocess.Popen(argv, cwd=cwd, stdin=subprocess.DEVNULL,
                             stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
    try:
        data, _ = child.communicate(timeout=timeout)
    except subprocess.TimeoutExpired:
        child.kill()
        child.wait()
        raise Rejected("probe-timeout")
    check(child.returncode == 0, "probe-failed")
    return data


class Attached:
    """Site adapters run in the test session. No login material in the manifest."""
    def __init__(self, config):
        self.c = config
        self.root = Path(config["mount"])
        self.workspace = self.root / config["workspace"]
        check(self.root.is_absolute() and self.root == self.root.resolve(strict=True)
              and self.workspace.parent == self.root
              and re.fullmatch(r"om-test-[a-zA-Z0-9-]+", config["workspace"]),
              "unsafe-workspace")
        self.mount = mount_id(self.root)
        self.pid = config["pid"]
        self.ticks = resources(self.pid)[0]
        with open(f"/proc/{self.pid}/exe", "rb") as binary:
            check(hashlib.file_digest(binary, "sha256").hexdigest() == config["build"],
                  "wrong-build")
        self.baseline = None

    def call(self, operation, *args):
        return invoke([self.c["adapter"], operation, *args], self.c["probe_seconds"])

    def guard(self):
        self.sample()
        check(self.workspace.resolve(strict=True) == self.workspace, "unsafe-workspace")
        proof = self.call("identity").strip()
        check(digest(proof) == self.c["identity_sha256"] and proof, "wrong-account")
        check(digest((self.workspace / "identity.txt").read_bytes().strip())
              == self.c["identity_sha256"], "wrong-mount")
        check(mount_id(self.root) == self.mount, "mount-lost")

    def sample(self):
        ticks, sample = resources(self.pid)
        check(ticks == self.ticks and mount_id(self.root) == self.mount, "mount-lost")
        return sample

    def save(self, ext, marker, prior):
        self.guard()
        target = self.workspace / ("probe." + ext)
        check(target.resolve(strict=True) == target and target.is_file(), "wrong-target")
        # A detached mount cannot redirect the editor into a backing directory.
        # The driver runs in this namespace and addresses our pinned directory.
        fd = os.open(self.workspace, os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            actual = Path(f"/proc/self/fdinfo/{fd}").read_text()
            check(re.search(r"^mnt_id:\s+(\d+)", actual, re.M)[1] == self.mount, "mount-lost")
            pinned = f"/proc/{os.getpid()}/fd/{fd}/probe.{ext}"
            check(not Path(pinned).is_symlink(), "wrong-target")
            check(digest((Path(pinned).parent/"identity.txt").read_bytes().strip())
                  == self.c["identity_sha256"], "wrong-mount")
            invoke([self.c["editor"], pinned, marker], self.c["probe_seconds"],
                   cwd=self.c["editor_dir"])
            expected = self.call("capture", ext, marker)
            text = office_text(expected, ext)
            check(marker in text, "stale-generation")
            if prior:
                check(all(m in text for m in prior), "prior-edit-lost")
            check(Path(pinned).read_bytes() == expected, "reopen-mismatch")
            check(invoke(["/bin/cat", pinned], self.c["probe_seconds"]) == expected,
                  "copy-mismatch")
            return expected
        finally:
            os.close(fd)

    def remote(self, ext):
        return self.call("read", ext)

    def fault(self, case):
        self.guard()
        # The fault service owns a distinct disposable mount. Its exit status
        # alone is insufficient (a skipped test can exit successfully).
        result = json.loads(self.call("fault", case))
        check(result.get("case") == case and result.get("result") == "verified"
              and result.get("lane") == self.c["fault_id"]
              and re.fullmatch("[0-9a-f]{64}", result.get("evidence", "")), "fault-unverified")
        return result["evidence"]

    def idle(self):
        rss = self.sample()["rss_kib"]
        check(0 < rss <= self.c["idle_rss_kib"], "idle-rss-limit")
        return rss

    def drain(self):
        metrics = json.loads(self.call("drain"))
        check(metrics.get("pending") == 0 and metrics.get("workers_busy") == 0,
              "queue-not-drained")
        rss = self.sample()["rss_kib"]
        check(0 < rss <= self.c["drain_rss_kib"], "rss-limit")
        if self.baseline is None:
            self.baseline = rss
        check(rss <= self.baseline + self.c["growth_kib"], "rss-growth")
        return rss


def work(conn, adapter, cfg, start):
    os.setsid()
    observer = mp.parent_process()
    try:
        saved = {}
        markers = {}
        for index, (day, slot, kind, case) in enumerate(schedule(cfg["mode"])):
            due = start + (day * DAY + slot * 3600) * cfg["scale"]
            while elapsed_clock() < due:
                check(observer.is_alive(), "observer-exit")
                conn.send(("idle", index))
                time.sleep(min(cfg["beat"] / 2, max(0, due - elapsed_clock())))
            check(cfg["scale"] == 0 or elapsed_clock()-due < 3600, "missed-slot")
            check(observer.is_alive(), "observer-exit")
            # Measure before the first daily edit and after the last idle
            # period. Fault activity must never restart the continuity mount.
            idle_rss = None
            if cfg["mode"] in ("window", "smoke") and slot == 0 and case == "docx":
                idle_rss = adapter.idle()
            conn.send(("begin", index, idle_rss))
            marker = ""
            fingerprint = ""
            drain_rss = None
            if kind == "save":
                marker = f'OM{cfg["run"]}D{day+1}S{slot+1}{case}Z'
                expected = adapter.save(case, marker, markers.get(case))
                check(expected, "empty-save")
                markers.setdefault(case, []).append(marker)
                saved[case] = expected
                conn.send(("ack", index, marker, digest(expected)))
            if kind in ("save", "final"):
                deadline = elapsed_clock() + cfg["publication_seconds"]
                while True:
                    remote = adapter.remote(case)
                    if remote == saved[case]:
                        check(elapsed_clock() <= deadline, "publication-timeout")
                        break
                    check(elapsed_clock() < deadline, "cloud-mismatch")
                    time.sleep(min(1, max(0, deadline - elapsed_clock())))
                fingerprint = digest(remote)
            elif kind == "fault":
                fingerprint = adapter.fault(case)
            else:
                drain_rss = adapter.drain()
            conn.send(("verified", index, fingerprint, drain_rss))
        conn.send(("end",))
    except Rejected as exc:
        conn.send(("failed", str(exc)))
    except Exception:
        conn.send(("failed", "adapter-error"))
    finally:
        conn.close()


class Ledger:
    def __init__(self, directory, cfg):
        self.path = Path(directory)
        self.path.mkdir(mode=0o700, exist_ok=False)
        self.log = (self.path/"events.jsonl").open("a")
        self.start = elapsed_clock()
        self.base = {k: cfg[k] for k in ("run", "mode", "build", "account_class")}
        self.emit("start", manifest=digest(json.dumps(cfg, sort_keys=True).encode()))

    def emit(self, event, **values):
        entry = dict(self.base, utc=datetime.now(timezone.utc).isoformat(),
                     elapsed=elapsed_clock()-self.start, event=event, **values)
        self.log.write(json.dumps(entry, separators=(",", ":"))+"\n")
        self.log.flush()
        os.fsync(self.log.fileno())


def observe(adapter, cfg, ledger, worker=work):
    """Own evidence and deadlines in a process distinct from all probes."""
    ctx = mp.get_context("fork")
    rx, tx = ctx.Pipe(False)
    start = elapsed_clock()
    proc = ctx.Process(target=worker, args=(tx, adapter, cfg, start))
    proc.start()
    tx.close()
    expected = list(schedule(cfg["mode"]))
    index, active, ack = 0, False, None
    beat = cfg["beat"]
    next_beat = next_sample = start
    deadline = start + beat * 2
    try:
        while True:
            now = elapsed_clock()
            check(not (ledger.path/"STOP").exists(), "operator-stop")
            check(now <= deadline, "scheduler-timeout")
            check(now < next_beat + beat, "heartbeat-gap")
            if now >= next_sample:
                check(now < next_sample + cfg["sample_seconds"], "sample-gap")
                ledger.emit("sample", **adapter.sample())
                now = elapsed_clock()
                check(now < next_beat + beat, "heartbeat-gap")
                next_sample += cfg["sample_seconds"]
            if now >= next_beat:
                ledger.emit("heartbeat")
                next_beat += beat
            if not rx.poll(min(0.25, max(0, min(next_sample, next_beat, deadline)-elapsed_clock()))):
                continue
            try:
                msg = rx.recv()
                check(elapsed_clock() <= deadline, "scheduler-timeout")
            except EOFError:
                raise Rejected("scheduler-exit")
            event = msg[0]
            if event == "failed":
                raise Rejected(msg[1])
            if event == "end":
                check(index == len(expected) and not active, "incomplete")
                check(elapsed_clock()-start >= 7*DAY*cfg["scale"], "short-window")
                proc.join(2)
                check(proc.exitcode == 0, "scheduler-exit")
                adapter.sample()
                check(not (ledger.path/"STOP").exists(), "operator-stop")
                ledger.emit("complete", operations=index, saves=sum(op[2] == "save" for op in expected))
                return
            check(index < len(expected) and msg[1] == index, "missing-or-duplicate")
            day, slot, kind, case = expected[index]
            info = dict(index=index, day=day+1, slot=slot+1, kind=kind, case=case,
                        lane="fault" if kind == "fault" else "continuity")
            if event == "idle":
                check(not active, "bad-idle")
                deadline = elapsed_clock()+2*beat
            elif event == "begin":
                check(not active, "duplicate")
                active = True
                deadline = elapsed_clock()+cfg["operation_seconds"]
                ledger.emit(event, **info, idle_rss_kib=msg[2])
            elif event == "ack":
                check(active and kind == "save" and ack is None, "invalid-ack")
                ack = msg[3]
                ledger.emit(event, **info, marker=msg[2], sha256=ack)
            else:
                check(event == "verified" and active, "skipped")
                check(kind != "save" or (ack and ack == msg[2]), "missing-ack")
                if kind == "fault":
                    check(re.fullmatch("[0-9a-f]{64}", msg[2]), "fault-unverified")
                ledger.emit(event, **info, sha256=msg[2], drain_rss_kib=msg[3],
                            simulated=cfg["mode"] == "rehearsal")
                index += 1
                active, ack = False, None
                deadline = elapsed_clock()+beat*2
    finally:
        rx.close()
        # A failed scheduler can leave an editor or a timed-out probe behind.
        if proc.is_alive() or proc.exitcode != 0 or index != len(expected):
            try:
                os.killpg(proc.pid, signal.SIGKILL)
            except ProcessLookupError:
                if proc.is_alive():
                    proc.kill()
            proc.join(2)


def run(cfg, directory, factory=Attached, worker=work):
    os.umask(0o077)
    ledger = Ledger(directory, cfg)
    try:
        observe(factory(cfg), cfg, ledger, worker)
        return 0
    except (Exception, KeyboardInterrupt) as exc:
        reason = str(exc) if isinstance(exc, Rejected) else "observer-error"
        ledger.emit("alert", reason=reason)
        (ledger.path/"ALERT").write_text(reason+"\n")
        if cfg.get("alert"):
            try:
                invoke([cfg["alert"], cfg["run"], reason], 10)
            except Exception:
                ledger.emit("notification-failed")
        return 1
    finally:
        ledger.log.close()


def validate(cfg):
    for name in ("run", "account_class", "fault_id"):
        check(re.fullmatch(r"[a-zA-Z0-9-]{1,32}", cfg[name]), "invalid-label")
    for name in ("build", "identity_sha256"):
        check(re.fullmatch("[0-9a-f]{64}", cfg[name]), "invalid-digest")
    for name in ("adapter", "editor", "alert"):
        check(Path(cfg[name]).is_absolute() and os.access(cfg[name], os.X_OK), "missing-adapter")
    for name in ("pid", "sample_seconds", "idle_rss_kib", "drain_rss_kib", "growth_kib", "probe_seconds",
                 "publication_seconds", "operation_seconds"):
        check(type(cfg[name]) is int and cfg[name] > 0, "invalid-limit")
    check(cfg["probe_seconds"] <= 60 and cfg["sample_seconds"] <= 60
          and cfg["publication_seconds"] < cfg["operation_seconds"] < 3600, "invalid-limit")
    check(cfg["mode"] in ("smoke", "window"), "invalid-mode")
    check(cfg["fault_id"] != cfg["workspace"], "shared-lane")
    cfg.update(scale=int(cfg["mode"] == "window"), beat=60)


def export_summary(directory):
    """Stream a week's evidence without retaining all the samples in memory."""
    samples = heartbeats = saves = index = 0
    alerts = []
    pending = acknowledgement = None
    with (directory/"events.jsonl").open() as stream:
        first = json.loads(next(stream, "{}"))
        check(first.get("event") == "start", "missing-start")
        fields = ("run", "mode", "build", "account_class")
        summary = {k: first[k] for k in fields}
        expected = list(schedule(first["mode"]))
        last = first
        for line in stream:
            event = json.loads(line)
            check(all(event[k] == summary[k] for k in fields), "mixed-runs")
            check(event["elapsed"] >= last["elapsed"] and last["event"] != "complete",
                  "invalid-order")
            last = event
            kind = event["event"]
            if kind == "sample":
                samples += 1
            elif kind == "heartbeat":
                heartbeats += 1
            elif kind == "alert":
                alerts.append(event["reason"])
            elif kind in ("begin", "ack", "verified"):
                check(index < len(expected) and event["index"] == index, "missing-or-duplicate")
                step = (event["day"]-1, event["slot"]-1, event["kind"], event["case"])
                check(step == expected[index], "wrong-operation")
                if kind == "begin":
                    check(pending is None, "duplicate")
                    pending = step
                elif kind == "ack":
                    check(pending == step and step[2] == "save" and acknowledgement is None,
                          "invalid-ack")
                    acknowledgement = event["sha256"]
                else:
                    check(pending == step, "missing-begin")
                    if step[2] == "save":
                        check(acknowledgement and acknowledgement == event["sha256"], "missing-ack")
                        saves += 1
                    index += 1
                    pending = acknowledgement = None
            else:
                check(kind in ("complete", "notification-failed"), "unknown-event")
    finished = (last["event"] == "complete" and index == len(expected)
                and samples > 0 and heartbeats > 0 and not alerts)
    if first["mode"] == "window":
        finished = finished and last["elapsed"] >= 7*DAY and heartbeats >= 7*24*60
    return dict(summary, saves=saves, samples=samples, heartbeats=heartbeats,
                alerts=alerts, finished=finished)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("start", "stop", "export", "rehearse"))
    parser.add_argument("directory", type=Path)
    parser.add_argument("--manifest", type=Path)
    parser.add_argument("--approved-run")
    args = parser.parse_args()
    os.umask(0o077)
    if args.action == "stop":
        check((args.directory/"events.jsonl").is_file(), "not-a-run")
        (args.directory/"STOP").touch()
        return 0
    if args.action == "export":
        summary = export_summary(args.directory)
        print(json.dumps(summary))
        return 0 if summary["finished"] and not summary["alerts"] else 1
    if args.action == "rehearse":
        from rehearsal import rehearse
        return rehearse(args.directory)
    check(args.manifest and args.approved_run, "approval-required")
    cfg = json.loads(args.manifest.read_text())
    validate(cfg)
    check(args.approved_run == cfg["run"], "wrong-run")
    check(not args.directory.resolve().is_relative_to(Path(cfg["mount"]).resolve()),
          "evidence-on-mount")
    return run(cfg, args.directory)


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, ValueError, KeyError, TypeError, Rejected):
        sys.exit("Invalid or unavailable run inputs. Use a new private evidence directory.")
