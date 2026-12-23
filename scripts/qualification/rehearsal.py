"""Accelerated, network-free schedule. Never accepts an operator manifest."""
import os
from pathlib import Path
import tempfile

from runner import check, digest, resources, run


class Fixture:
    """Independent expected bytes and simulated storage in a throwaway workspace."""
    def __init__(self, cfg):
        self.base = Path(cfg["fixture"])
        self.pid = os.getpid()
        for name in ("mounted", "service", "fault"):
            (self.base/name).mkdir()
        self.previous = {}
        self.failure = cfg.get("inject")

    def sample(self):
        return resources(self.pid)[1]

    def save(self, ext, marker, prior):
        target = getattr(self, "target", self.base/"mounted")/("probe."+ext)
        old = self.previous.get(ext, b"")
        expected = old + marker.encode() + b"\n"
        if self.failure != "stale" or not old:
            with target.open("wb") as stream:
                stream.write(expected)
                stream.flush()
                os.fsync(stream.fileno())
        reopened = target.read_bytes()
        (self.base/"service"/ext).write_bytes(reopened)
        check(reopened == expected, "stale-generation")
        self.previous[ext] = expected
        return expected

    def remote(self, ext):
        if self.failure == "cloud":
            return b"older"
        return (self.base/"service"/ext).read_bytes()

    def fault(self, case):
        # This is a schedule receipt only. Physical faults are separate probes.
        return digest(("simulated-" + case).encode())

    def drain(self):
        check(all(self.remote(k) == v for k, v in self.previous.items()), "queue-not-drained")


def profile(directory):
    return dict(mode="rehearsal", run="offline", account_class="synthetic", build="fixture",
                scale=0, beat=1, sample_seconds=0.1, publication_seconds=0.1,
                operation_seconds=4, fixture=str(directory))


def rehearse(directory):
    with tempfile.TemporaryDirectory() as tmp:
        return run(profile(tmp), directory, Fixture)
