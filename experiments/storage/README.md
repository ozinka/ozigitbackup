# Storage Engine experiment

See the [combined mirror results](combined.md) for repeated crash recovery, disk faults, multi-ref coverage and RSS measurements.

Run from this directory with Go 1.22+, Git and Git LFS on PATH. The optional Linux reflink case requires GNU cp and a supporting filesystem for the temporary directory. It fails explicitly if cloning is unsupported. No external Go modules, credentials, NAS or remote services are required.

```sh
go vet ./...
go test -count=1 -v ./...
```

All repositories are synthetic and live under Go test temporary directories. Git transport is limited to local files. The default comparison creates a deterministic 1 MiB Git blob and four distinct 64 KiB LFS objects. It tracks one known file and copies generated payloads into a repository-local pool directly. This isolates storage behavior from GitHub and LFS server behavior.

Six observations cover an initial commit, a replacement LFS file, ordinary file deletion, a new unrelated root, a fast-forward and another unrelated root. The first rewrite initially lacks its required payload. The test checks the previous state before supplying it. After moving the source and stage away, the test clones every archive, compares refs and symbolic HEAD, verifies Git and LFS content, and checks out the deleted file from its parent commit.

## Comparison

Each strategy uses the same staging mirror and active bare repository. The control also writes a bundle after each change. Incident bundles capture the previous tip before updating active refs. The rename strategy prepares a fresh replacement and verifies the old repository in the gap between renames. The optional Linux case copies the old mirror using reflinks before updating it.

Archive, active and LFS totals sum regular file lengths after publication. Peak metrics also include staging and verification scratch space. The timer includes archive creation, replacement preparation, active updates and verification. It excludes fixture generation, staging, LFS ingestion and final recovery. Timings are single observations affected by startup, cache and filesystem. Neither metric measures physical SSD writes.

The size comparison holds expected manifests in memory. A separate [restart and capacity experiment](results.md) uses persistent manifests for process recovery. Both use a single branch and lack a durable production journal, remote authentication and capacity controls. Do not use this experiment for real backups.

## Initial run on Darwin arm64

Go 1.27.5, Apple Git 2.54.0 and Git LFS 3.8.1. All three portable cases passed. Linux reflink was skipped. The shared LFS pool used 262,144 bytes in each case.

| Strategy | Archives | Archive bytes | Active bytes | Publication and verification |
| --- | ---: | ---: | ---: | ---: |
| Incident bundle | 2 | 2,099,811 | 1,080,322 | 1.39 s |
| Rename with replacement | 2 | 2,157,888 | 1,078,208 | 1.27 s |
| Bundle per change | 6 | 6,298,218 | 1,080,318 | 2.22 s |

Most of the archive size difference comes from how many states are retained. The control offers more restore dates. See the follow-up measurements before interpreting this small fixture.
