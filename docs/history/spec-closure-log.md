# Spec Closure Log

## Entries

### 2026-12-23 - 001-recovery-and-status

- **Spec:** `docs/specs/001-recovery-and-status/`
- **Title:** Recovery and user-visible status requirements
- **Final spec commit:** `953a9d4a0f3a579386460f8fa9484e01cc5b70e8`
- **Closure cleanup commit:** `pending-cleanup-commit`
- **Closure action:** removed
- **Durable docs updated:**
  - `docs/1-requirements/srs/3-specific-requirements.md`
  - `docs/4-testing/manual-crash-recovery-testing.md`
  - `docs/3-implementation/offline-functionality.md`
  - `docs/2-architecture/software-design-specification.md`
- **Verification summary:** [Recovery and status review](../updates/2026-12-23-recovery-status.md) records 43 filesystem and 20 Graph race-enabled tests and two command builds. SLM reported no blocking gaps.
- **Residual risks:**
  - Production writing remains on hold pending live account verification, resource qualification, representative migration and rollback.
- **Follow-up:** [R003 and R004](../roadmap/README.md#dependencies-and-release-decision) own B013–B018 and desktop qualification under B021.

### 2026-12-23 - 000-save-integrity

- **Spec:** `docs/specs/000-save-integrity/`
- **Title:** Durable document saves requirements
- **Final spec commit:** `d1d0bd43dc9cc226f4d0e134be7e749e4adcf98c`
- **Closure cleanup commit:** `2cb86f0ddfef`
- **Closure action:** removed
- **Durable docs updated:**
  - `docs/1-requirements/srs/3-specific-requirements.md`
  - `docs/4-testing/manual-crash-recovery-testing.md`
  - `docs/2-architecture/software-design-specification.md`
  - `docs/3-implementation/offline-functionality.md`
- Implementation commits `18798d3` and `d9a766c`. Review and recovery exercise `cd5063a`.
- **Verification summary:** [T001–T007 evidence](../updates/2026-12-23-save-review.md) includes 12 focused Docker race passes, editor readback and separate live downloads. SLM found no blocking gaps or outstanding package references.
- **Residual risks:**
  - Production writing remains on hold pending conflict recovery, migration, binary rollback, live replacement, resource pressure and soak testing.
- **Follow-up:** [B010 in spec 001](../updates/2026-12-23-recovery-status.md) covers UC-FS-003 conflict copies and user resolution. [B017 in spec 002](../specs/002-resource-pressure/tasks.md) covers live qualification. See the [roadmap](../roadmap/README.md#dependencies-and-release-decision) for the other release gates.
