# Incremental mirror and atomic CURRENT

The [combined harness](mirror_test.go) uses synthetic data, an exclusive file lock and local Git transport. It compares a verified staging mirror against the published mirror. The experiment stores no credentials and never accesses a NAS.

## Reproduce

Run from the storage experiment directory with the [local prerequisites](README.md). RSS sampling additionally requires a Unix ps with process group IDs and RSS in KiB. Reserve 16 GiB of temporary space for the optional large runs.

```sh
go vet ./...
go test -race -count=1 -timeout 15m ./...
OZI_RSS=1 go test -v -count=1 -timeout 40m -run '^TestMirrorResources$'
```

## Publication and recovery

1. Reconcile any pending manifest under the writer lock. The old manifest must match if the intended Git refs did not land. Otherwise check the intended refs, symbolic HEAD, reachable payloads and full Git fsck before completing the manifest rename. Stop on ambiguity.
2. Fetch into the disposable mirror. Validate LFS objects by digest and size. Reject an empty replacement. Detect deleted refs, changed tags and non-fast-forward branches. In this fixture even one branch deletion causes a rollover.
3. For compatible changes, write next.json before atomic fetch into the active version. A retry reconciles next.json. Ordinary file deletion retains historical LFS data.
4. For an incident, clone a complete replacement without local object sharing. Name it from the predecessor and the initial manifest so a retry can reuse a verified candidate. The name identifies the version at creation. Its active manifest may subsequently advance. An unpublished candidate does not become active just because its directory exists.
5. Check the candidate and atomically replace CURRENT. Other version directories remain available. On a repeated run with no changes, verify the existing state without creating another version.

## Failure exercises

| Test | Injection and assertion |
| --- | --- |
| TestMirrorRestarts | Seven observations in one store. Kill the worker during LFS publication, before and after the incremental fetch, then five times per rewrite across two rewrites. Recover in fresh processes. Verify subsequent progress, exactly three versions and offline recovery. |
| TestMirrorFullDisk | Write half a temporary payload, intent, manifest or pointer and raise ENOSPC. The active point must stay usable after each failure. Retry and restore both versions. |
| TestMirrorDamage | Change the candidate manifest, flip a byte in the Git pack and alter LFS bytes without changing length. Each case must fail before switching. Restore the fixture bytes explicitly, then retry. |
| TestMirrorCorruptActive | Reject an invalid pointer and truncated active manifest. Check that a truncated bundle cannot yield the expected refs. |
| TestMirrorManyRefs | 501 branches and 501 tags, including an annotated tag. Exercise ordinary updates, a moved tag, a side branch advance and rewind, simultaneous removal of 400 branches and 400 tags, and an unchanged retry. Recover all four versions. |
| TestMirrorUnavailable | Hold the writer lock, remove the source and substitute an empty repository. Each attempt must leave the baseline intact. |

All six combined functional tests passed with the Go race detector, including 13 process kills in the same store. The failure tests use 1 MiB Git fixtures. The earlier [restart matrix](results.md) also tests 64 MiB. The combined offline drill moves both source and staging paths aside, verifies manifests and LFS data, clones retained repositories with local shortcuts disabled and checks refs and Git integrity. The deletion fixture also materializes the historical file with Git LFS.

These are controlled fault injections. ENOSPC is raised by the test writer without filling a device. SIGKILL targets the worker at boundaries between operations. The experiment does not flush every write for power-loss durability, kill Git inside ref updates or prove behavior on a full DSM filesystem. Corruption detection does not reconstruct missing data.

## Resource method

The [resource test](memory_test.go) runs six updates with two unrelated replacements and then restores three versions. The [disk sampler](space_test.go) counts versions, CURRENT, LFS, staging and replacement data. It excludes the generated source and later restore drill. Disk numbers include verification while publishing.

Each sync runs in a separate process group. A parent samples resident memory roughly every 100 ms using ps. Worker RSS covers the Go child. Group RSS sums the worker and same-group helpers such as Git at each sample. Peaks may occur at different times. Shared pages can be counted more than once, file-backed mappings contribute to RSS and brief peaks can be missed. Excluded processes include the sampler, fixture generator and offline recovery. Inputs use the same seeded Git files and small LFS payloads as the [comparison](results.md).

## Observed resources

One run per size on macOS arm64 with Go 1.27.5, Apple Git 2.54.0 and Git LFS 3.8.1. All sizes below are MiB. The retained column excludes the staging mirror, which remains cached in the experiment. The total peak includes it. Each run produces two archives and one active version.

| Base data | Retained logical | Peak logical | Peak allocated | Peak worker RSS | Peak group RSS | RSS samples |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 64 | 192.4 | 256.4 | 256.9 | 8.1 | 272.2 | 167 |
| 256 | 768.6 | 1024.7 | 1073.2 | 8.3 | 1016.4 | 817 |
| 1024 | 3073.3 | 4097.6 | 4136.6 | 8.3 | 1457.3 | 2180 |

The 1 GiB run reached about 4.04 GiB of allocated storage and 1.42 GiB of sampled group RSS. At that size the disk peak was close to the earlier two-rename approach. The advantage of CURRENT is that an active name remains available during rollover. Start with one worker. Measure the whole group under representative DSM limits before increasing concurrency. Do not extrapolate a fixed ratio from these runs. Only one known LFS path with small payloads is exercised. A production implementation should stream LFS data and avoid reading entire objects into memory.
