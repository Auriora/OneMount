"""Private helper for the network-isolated two-mount Go fixture."""
import json
from pathlib import Path
import sys
import time
from rehearsal import Fixture, profile
from runner import check, digest, mount_id, run


class Mounted(Fixture):
    def __init__(self, cfg):
        super().__init__(cfg)
        self.control, self.target, self.fault_root = map(Path, sys.argv[1:])
        self.origin = mount_id(self.target)
        self.other = mount_id(self.fault_root)
        self.fault_pid = (self.fault_root/"instance").read_bytes()
        check(self.origin != self.other, "shared-lane")

    def sample(self):
        check(mount_id(self.target) == self.origin, "mount-lost")
        return super().sample()

    def save(self, ext, marker, prior):
        if self.failure == "unmount":
            (self.control/"unmount").touch()
            time.sleep(0.25)
        self.sample()
        return super().save(ext, marker, prior)

    def fault(self, case):
        if case == "daemon-exit":
            before = [(self.target/("probe."+ext)).read_bytes() for ext in self.previous]
            (self.control/"restart").touch()
            while not (self.control/"restarted").exists():
                time.sleep(0.02)
            # Linux can recycle the mount ID immediately after an unmount.
            check(self.origin != mount_id(self.fault_root), "shared-lane")
            check(self.fault_pid != (self.fault_root/"instance").read_bytes(), "restart-missing")
            self.sample()
            check(before == [(self.target/("probe."+ext)).read_bytes() for ext in self.previous],
                  "continuity-changed")
            return digest(b"restart-observed")
        return super().fault(case)


def main():
    root = Path(sys.argv[1])
    for name in ("schedule", "unmount"):
        path = root/name
        path.mkdir()
        cfg = profile(path)
        cfg.update(inject=name, operation_seconds=10)
        result = run(cfg, path/"run", Mounted)
        events = [json.loads(x) for x in (path/"run"/"events.jsonl").read_text().splitlines()]
        if name == "schedule":
            assert result == 0 and events[-1]["saves"] == 112, events[-1]
            print("112 mounted saves, fault daemon restarted, continuity identity unchanged")
        else:
            assert result != 0 and events[-1]["reason"] == "mount-lost", events[-1]
            print("unmount rejected before fallback write")


if __name__ == "__main__":
    main()
