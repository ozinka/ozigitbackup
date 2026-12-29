# Restart and disk measurements

These local experiments exercise SAFE-2, SAFE-3, LFS-1, HIST-1 and REST-1. They use generated repositories and file-only Git transport on macOS arm64 with Go 1.27.5, Apple Git 2.54.0 and Git LFS 3.8.1. Run from this directory. The large sweep is opt-in. Allow at least 16 GiB free in the temporary filesystem for the 1 GiB fixture, source and restore copies.

```sh
go test -count=1 -v -run '^TestRestart$'
OZI_LARGE=1 go test -timeout 15m -count=1 -v -run '^TestLargeRestart$'
OZI_LARGE=1 go test -timeout 45m -v -count=1 -run '^TestLargeStorage$'
```

Select a single case with a test filter such as `-run '^TestLargeStorage$/^256MiB$/^rename$'`. Linux reflink requires a supporting temporary filesystem and GNU cp. The macOS run skips this case.

## Process restart

[TestRestart](restart_test.go) uses a fixture with independent old and new roots and distinct LFS payloads. Before publication the test writes JSON manifests and removes the source. A child process receives SIGKILL at a selected boundary. The parent checks the signal and starts two successive recovery processes without supplying the expected tip. Both must independently report the correct commit. Verification includes full Git fsck, refs, symbolic HEAD, reachable LFS pointers, payload size and SHA-256. The old point must remain independently recoverable.

| Strategy | Kill boundary | Expected state on restart |
| --- | --- | --- |
| CURRENT | Candidate prepared, directory published, or temporary pointer written | Old. Ignore unpublished candidates and temporary pointers. |
| CURRENT | Pointer replaced | New. Preserve the old directory. |
| Two renames | Candidate prepared | Old. |
| Two renames | Old directory moved to archive | Verify the archive and restore its active name. Keep the candidate. |
| Two renames | Candidate moved to active | New. Preserve the archive. |
| Incident bundle | Simulated partial bundle header or verified archive published | Old. Ignore incomplete scratch files. |
| Incident bundle | Atomic fetch complete, active manifest stale | New. Validate against the pending manifest before replacing the stale one. |
| Incident bundle | Manifest replaced | New. Recover the old version separately from its bundle. |

All 11 cases passed at both 1 MiB and 64 MiB, for 22 process kills and 44 recovery runs. CURRENT avoids a missing active name. Two renames need explicit repair. An atomic fetch alone cannot commit the separate manifest. Preserve transaction evidence until Git and metadata agree.

These tests cover process death between operations. They do not simulate device power loss, loss of unflushed data, a kill inside a Git subprocess, disk exhaustion or competing writers. The harness keeps the prepared state available and tests one transition per temporary directory. It does not yet test another interrupted transition on the same recovered store.

## Capacity method

[TestLargeStorage](space_test.go) repeats the [six-observation workload](README.md) with seeded incompressible Git data split into 16 MiB files. The base files remain identical through both unrelated history rewrites. Four distinct 64 KiB LFS objects contribute 256 KiB together. The variable is Git payload size, not branch count, LFS volume or history depth.

- Retained logical bytes cover active mirror, archives and LFS pool after the last update.
- Scratch peak includes the staging mirror plus verification clone or prepared replacement. The staging mirror may remain cached between runs.
- The total peak includes retained and scratch paths at the same time. It excludes the source, Git toolchain, filesystem metadata outside regular files and the later user restore drill. Separate maxima need not coincide.
- The sampler walks the six paths every 20 ms and at explicit verification checkpoints. Logical bytes use file lengths. Allocated bytes use file block counts times 512. Walks are not atomic and can miss short spikes. Shared extents may be counted multiple times. Neither metric measures NAND writes or SSD wear.

## Observed capacity

All numbers are MiB, rounded to one decimal. Each row is a single local run. The two incident strategies preserve two archives plus the active state. The control preserves six bundles plus the active mirror.

| Base data | Strategy | Retained logical | Peak scratch logical | Peak total logical | Peak total allocated |
| ---: | --- | ---: | ---: | ---: | ---: |
| 64 | Incident bundle | 192.3 | 128.1 | 320.4 | 320.8 |
| 64 | Rename with replacement | 192.4 | 128.1 | 256.4 | 256.9 |
| 64 | Bundle per change | 448.4 | 128.1 | 576.5 | 576.9 |
| 256 | Incident bundle | 768.5 | 512.2 | 1280.7 | 1305.0 |
| 256 | Rename with replacement | 768.6 | 512.2 | 1024.7 | 1061.4 |
| 256 | Bundle per change | 1792.8 | 512.2 | 2305.1 | 2345.2 |
| 1024 | Incident bundle | 3073.2 | 2048.7 | 5121.9 | 5155.2 |
| 1024 | Rename with replacement | 3073.3 | 2048.7 | 4097.6 | 4137.0 |
| 1024 | Bundle per change | 7170.5 | 2048.7 | 9219.2 | 9303.4 |

The rename strategy had the smallest observed peak at each size. Its prepared replacement becomes the active directory, so the final archive and active copy already account for that temporary space. Bundle verification creates an additional independent clone. At 1 GiB the difference in peak allocation was about 1 GiB even though both incident strategies retained about 3 GiB. Most of the extra space for per-change bundles buys more recovery dates.

The [follow-up experiment](combined.md) measures stable version directories with an incremental mirror and atomic CURRENT. Avoid extrapolating these ratios to many concurrent jobs, high LFS churn, different history or DSM filesystems.
