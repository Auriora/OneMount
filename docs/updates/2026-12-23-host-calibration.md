# Desktop host memory calibration

**Date** 2026-12-23

## Summary

[Spec 002 T005.2](../specs/002-resource-pressure/tasks.md) measures the process running the OneMount filesystem and the resources of its isolated desktop container separately. The [profile script](../../scripts/profile-qualification-host.sh) runs DOCX and XLSX once each with swap disabled and once each with a 256 MiB swap ceiling. The [qualification runner](../4-testing/qualification-runner.md) checks idle RSS before each day's first edit and before final readback. It checks post-drain RSS and growth against the first drain independently.

## Verification

The working tree based on 123cb0d used Linux Mint 22.3 x86-64, kernel 7.0.0-44-generic, 16 logical CPUs and approximately 31 GiB host RAM. Docker used cgroup v2 with a 1536 MiB memory limit for the entire desktop, GOMAXPROCS 2, GOMEMLIMIT 384 MiB and the normal WebKit 4.1 build without race instrumentation. The test used the default 64 MiB mount and 128 MiB process transfer budgets. The local service was simulated, networking disabled and the editor was OnlyOffice Desktop Editors 10.0.0 under Xvfb. No host memory or swap settings changed.

Each fresh process mounted FUSE, populated 1000 synthetic files with 32-character IDs and took 20 idle samples at 100 ms intervals. A separate child touched 320 MiB of private memory. In swap-enabled runs it requested pageout of 64 MiB. The swap readings below cover the entire container. They cannot establish which process paged out.

Three cycles per process submitted five 100 MiB sparse uploads. Four held 48 MiB of transfer credits at their first chunk while the fifth waited. The mounted details view verified every size on every cycle. The first cycle also performed an actual editor save, close, reopen and copy. The expected journal bytes matched an independent simulated service download. Each cycle verified the transfer byte counts and zero outstanding credits, then sampled RSS 20 times over approximately two seconds. No forced garbage collection was used.

| Swap cap and document | Idle RSS KiB | Drain 1 KiB | Drain 2 KiB | Drain 3 KiB | Highest sampled active RSS KiB | Highest sampled cgroup swap KiB |
|---|---:|---:|---:|---:|---:|---:|
| 0 DOCX | 52796–52800 | 53892 | 53576 | 53384 | 56096 | 0 |
| 0 XLSX | 52612–52616 | 53944 | 53628 | 54592 | 55696 | 0 |
| 256 MiB DOCX | 52124–52144 | 53800 | 53792–53796 | 53504 | 54852 | 65536 |
| 256 MiB XLSX | 52328–52340 | 53772 | 53748–53812 | 46840 | 55340 | 239632 |

All four cases passed with zero container restarts and zero OOM kills. Across twelve cycles, checking 1000 attributes took 429–509 ms. Eleven drains completed in 67–118 ms. The final XLSX drain under swap took 1.071 seconds and coincided with 239632 KiB of cgroup swap. The lower RSS in that sample does not establish lower memory demand. Keep swap and latency measurements alongside RSS. The highest whole-container memory peak was 1462024 KiB, including the desktop, pressure child and filesystem cache.

A separate repeat of the swap-enabled XLSX case passed with 64 MiB of cgroup swap. Drains took 82, 58 and 59 ms. Post-drain RSS reached 55352 KiB. The whole cgroup reached its 1536 MiB memory limit and reported 1527 max events with zero OOM kills. This pressure result does not justify using the cgroup limit for everyday desktop sizing. Retain the original slow sample. The repeat does not establish a causal link between swap and delay.

An initial build hit a package helper name collision. The first runnable fixture intercepted an unrelated drive request and broke the editor check. Routing only the synthetic streams to the transfer sink corrected the fixture. The four results above come from a complete subsequent matrix. Thirteen Python checks passed, including idle, drain and growth boundaries and rejection of an accelerated window export. Go vet and shell syntax checks passed. The original race-enabled mixed-transfer regression passed in 44.11 seconds with the unchanged 768 MiB limit and swap disabled.

## Remaining work

The project owner deferred approval until candidate testing. The task register separates completed calibration (T005.2) from candidate measurements (T005.9) and approval (T005.10). Both active specifications were checked for other tasks marked partial. None were found. Measure the candidate CLI with a representative cache before freezing the [host limits](../4-testing/resource-pressure-qualification.md#host-calibration). Recheck the approved limits during supervised smoke testing. The measured process includes Go test and mock overhead. These short intervals cannot establish seven-day stability or diagnose the original OneDriver incident. A different host or workload requires its own measurements. Production writing remains on hold.
