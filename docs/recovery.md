# Recovery design P2

**[Automatic rollover accepted](decisions/0002-rollover.md). Physical format proposed.** Treat GitHub as potentially hostile and the NAS operator as trusted. A [mirror](https://git-scm.com/docs/git-clone#Documentation/git-clone.txt---mirror) is a disposable fetch cache. Remote updates can overwrite refs. Each published point must remain recoverable after deleting the cache, catalog and credentials.

## Recommended layout after the local experiment

[ADR 0003](decisions/0003-storage.md) is pending. The [combined test](../experiments/storage/combined.md) uses CURRENT, `versions/<id>/git`, a manifest per version and a shared LFS pool. The published bare repositories must be usable without the staging mirror. A normal fast-forward updates one version with an intent file. A rewrite preserves the old directory and publishes a new one. Do not equate every successful check with an independently restorable date.

For an offline drill on this layout, select a verified version directory and clone its git subdirectory into an empty destination using the following command.

```sh
git clone --mirror --no-local "$VERSION/git" recovered.git
git -C recovered.git fsck --full
git -C recovered.git show-ref --head
git -C recovered.git symbolic-ref HEAD
```

Compare refs and symbolic HEAD with the selected manifest. Check all referenced LFS objects independently and perform the LFS checkout described below. An unresolved intent, corrupt manifest or invalid CURRENT must trigger investigation before trusting the active state.

## Storage Engine comparison

Primary candidate: incrementally fetch into isolated refs or a staging mirror. Compare with the last published bare repository before mutating its refs. Advance ordinary fast-forwards without a full archive, even when a commit deletes files. Preserve pre-incident refs and all dependent payloads before automatic rollover. Test independent recovery after losing the source and scratch mirror. Avoid object alternates, links to mutable caches and unprotected mirror pruning. An observation only offers date recovery if its state can still be reconstructed.

Compare the following on identical histories. Report new logical bytes separately from physical device writes. Directory size alone cannot establish SSD wear.

- Same-filesystem directory rename with an independently prepared replacement. Include replacement creation and test failure between steps.
- Optional copy-on-write reflink on a compatible filesystem. Fail explicitly when unavailable. Never silently substitute a full recursive copy.
- Verified self-contained bundle of the previous state only on incidents, followed by incremental active updates.
- Full bundle per changed state as a control. The protocol below describes that control. Adapt publication and restart checks for each candidate before choosing P2.

## Control design for per-change bundles

Create a dedicated OziGitBackup subdirectory in a user-selected folder on either volume. Never manage sibling files. Partition by provider, host and stable repository ID. Under each repository keep the following.

- `points/<utc>-<unique-id>/` holds a versioned JSON manifest, sorted `refs.txt` from `git show-ref --head`, a separate symbolic HEAD record and a self-contained [Git bundle](https://git-scm.com/docs/git-bundle) for a changed Git state.
- `objects/lfs/<sha256>` holds verified LFS payloads once per repository. Include the exact OIDs, sizes and relative paths in each manifest. Future assets can use a similar pool.
- `staging/` holds incomplete writes on the same filesystem. Keep staged data outside the replicated tree. A volatile cache may be rebuilt elsewhere.

Record start and finish UTC times, repository identity, display name, Git object format, component coverage, byte sizes, SHA-256 checksums and verification result. Record point role, baseline ID and rollover events in portable sidecars so loss of SQLite cannot silently promote a candidate. Use relative paths validated beneath the root. Store no credentials or authenticated URLs. Source files may already contain sensitive data. Protect the entire share. Checksums detect corruption but cannot establish authenticity against an attacker controlling the NAS.

## Bundle capture and publication

1. Lock by stable identity. Check mount identity, permissions, free space and quota. If a known repository loses access or disappears, record an incident and leave every point untouched. On incomplete pagination never infer deletion.
2. Start with `git clone --mirror` from a clean URL. Fetch incrementally into the disposable cache. Pruning is allowed only there after checking that the previous verified point exists independently. Reject shallow or partial history. Capture remote default branch separately and check ref stability across the run. Retry boundedly on drift.
3. Compare the complete candidate with the current verified manifest. Check branch ancestry with `git merge-base --is-ancestor` using both histories and replacement objects disabled. Missing evidence is inconclusive. Flag any non-fast-forward, deleted branch, deleted or moved tag, default branch switch, unexpected identity change or inconclusive comparison. Compare user branches and tags separately from volatile provider-managed refs. Stop on identity mismatch. On a confirmed rewrite, mark the prior point for permanent protection from automatic expiration and continue verification. Group mass changes in one alert. An inconclusive comparison blocks switching until a reliable comparison is possible.
4. For a changed nonempty ref set create `git bundle create <path> --all` from the isolated mirror. Reject prerequisite bundles. Verify in an empty repository, clone independently, run `git fsck --full` and compare all refs and HEAD. Handle an initially empty repository with an explicit empty manifest and unborn HEAD. A formerly populated repository becoming empty triggers an alert and cannot replace its baseline.
5. For LFS use [git lfs fetch --all](https://manpages.debian.org/trixie/git-lfs/git-lfs-fetch.1.en.html) against the validated endpoint. Enumerate reachable pointer OIDs across history and verify every payload by size and hash. Never automatically run git lfs prune. Preserve verified objects even when absent upstream. A required payload missing locally and unavailable upstream, or a size or hash mismatch, blocks activation. Verify historical payloads after an ordinary deletion and after a rewrite. Keep diagnostic Git-only data separate. Future wiki and API exports need independent timestamps and coverage because Git and REST have no shared transaction.
6. Persist verified objects first. Flush files and directories, publish the complete staged directory by atomic rename to a new name and sync its parent before indexing in SQLite. Verify filesystem behavior on the target. Recover a lost index by scanning manifests. Ignore unfinished staging. Never overwrite an existing point. On failure or low space stop and alert.
7. Record unchanged successful checks against the existing point when refs, HEAD and covered components match and remain valid. Resolve a date to the latest verified observation at or before it. Show observation time, gaps, component coverage and rollover incidents.

## Automatic rollover and detection limits

The first verified observation establishes a baseline. No ancestry check can prove the first capture was historically correct. [Git ancestry](https://git-scm.com/docs/git-merge-base) detects a previously observed tip disappearing from a branch history. It cannot identify intent, an incident reverted between polls or a destructive ordinary commit that preserves ancestry. Show the last verified time and warn on overdue jobs. A separate optional daily ref check can shorten detection latency but cannot recover data never captured.

- Stage and verify the replacement before changing the active point. Under the repository lock, persist the previous point protection and incident record first. Then atomically replace a small CURRENT file on the same filesystem with the new unique point ID and sync its parent. Keep data directories stable. Never select by timestamp alone. Reconcile interrupted switches against the durable pointer and validated manifests. If ambiguous, preserve both and alert.
- Continue from the new tip without confirmation. Archive every distinct rewrite, including multiple rewrites on the same day. An unchanged retry creates no duplicate. Record old and new tips, affected refs and verification results. Alert on detection and report whether the switch succeeded. Retry failed notifications independently. A verified capture establishes recoverability, not trust in the author.
- On missing objects, failed verification, low space or loss of access, retain the previous current point and archives. Never overwrite them to free space. Other repositories continue. Lower the alert severity for routine merged feature branch removal when all commits remain reachable. Escalate mass loss.
- Housekeeping lists protected versions. **Acknowledge** only marks an alert as seen. **Delete archived version** requires separate confirmation identifying the exact point and replica impact. Recheck the current point under lock. Refuse deletion of the current or last good point, explicitly pinned data, active restores or required dependencies. Remove only the selected archive. Defer shared-object cleanup until safe reachability checks exist.

## External nightly replication

The owner already mirrors a parent directory to another volume using [rsync --del](https://man7.org/linux/man-pages/man1/rsync.1.html), an alias for --delete-during. Treat this as disk redundancy only. Keep the published points, CURRENT, incident evidence and LFS pool together. Keep work files, live SQLite and credentials outside the mirrored tree. Deleting a local archive can delete the replica on the next run. Do not manage or change the external job.

A local atomic switch cannot make a concurrent directory copy atomic. Verify referenced objects and checksums before restoring from a replica. Fall back to an older complete point if the new copy is incomplete.

## Retention and capacity

Initially disable automatic expiration. Protect the current verified point, pinned points and all pre-rewrite archives. Suspend expiration on access loss, integrity errors or missing repositories. Later offer daily, weekly and monthly buckets with a preview, explicit policy activation, grace period and audit record. Remote activity must never trigger emergency deletion. Rate-limit capture and reserve free space to contain storage exhaustion.

Git packs compress within a bundle. Changed full bundles can duplicate almost the entire history. Budget for the cache, sum of retained bundles, unique payloads, candidate, verification clone and safety margin. For example, 30 changed points at 2 GiB each consume about 60 GiB in bundles alone. Measure real churn before setting defaults.

If this is too large, evaluate an append-only bare object store with protected per-point refs and on-demand full exports. Shared objects increase corruption impact and complicate garbage collection. Incremental bundles introduce prerequisite chains. Require a proven offline rebuild and compaction drill before switching. For shared blobs, mark references from every surviving manifest, pin, candidate and active restore under lock. Abort cleanup on unreadable metadata. Sweep only after a grace period and a second check.

Optional immutable snapshots or an independent offline copy reduce exposure to NAS compromise and hardware loss. Ordinary filesystem permissions alone cannot guarantee immutability against the writer.

## Offline recovery drill

For a nonempty Git point, start in a fresh scratch directory with the point mounted read-only. Disconnect the network. Verify manifest checksums first. Set POINT to the absolute point directory. Use an isolated Git configuration and stop on any failure.

```sh
set -eu
: "${POINT:?Set POINT to the absolute point directory}"
git init --bare verify.git
git -C verify.git bundle verify "$POINT/repo.bundle"
git clone --mirror "$POINT/repo.bundle" recovered.git
git -C recovered.git fsck --full
git -C recovered.git show-ref --head > recovered.refs
diff -u "$POINT/refs.txt" recovered.refs
git -C recovered.git symbolic-ref HEAD
```

Compare symbolic HEAD with the manifest. If several branches share a tip, explicitly set the recorded branch with `git symbolic-ref` in the recovered repository and recheck. For an empty point initialize a bare repository with the recorded initial branch. Preserve the original read-only point. Do not fetch from the restored mirror remote.

For LFS, populate a clean clone's local LFS object directory from the manifest using the standard two-level OID prefix layout before offline checkout. Verify all payload hashes and compare materialized files across branches. Test this separately before promising LFS recovery. A ZIP of a selected tree omits Git history.

### Local evidence

The [Go experiment](../experiments/storage/README.md) compares publication methods and restores historical LFS content. In [restart and capacity tests](../experiments/storage/results.md), fresh processes recovered from 11 publication boundaries on two fixture sizes. A two-rename gap required restoring the old active name. A completed fetch with a stale manifest required matching candidate refs, HEAD and LFS before finishing publication. An atomic CURRENT switch avoided both gaps in the isolated pointer experiment. The combined follow-up also recovered after repeated process kills. Power-loss safety and P2 approval remain open.

Apple Git 2.54.0 restored a synthetic repository from a full bundle after an orphan replacement of main, branch deletion, annotated tag deletion and pruning the cache. Both original and cache paths were moved aside. Empty-repository bundle verification, mirror clone, full fsck, ref comparison and symbolic HEAD inspection passed. No LFS, DSM, network isolation or crash durability test was performed.

A second disposable local experiment used Git LFS 3.8.1 and macOS openrsync. It replaced main with an unrelated root, copied two full bundles and the LFS object pool, then moved the source and publication folders aside. Both replica bundles passed independent verification, mirror fsck and ref comparison. Both working copies passed LFS fsck and yielded the expected distinct file contents. The ancestry check detected the rewrite. A dry run with --delete listed the original bundle for removal after its source directory was moved away. This tests static local copies only. The actual NAS job, concurrent publication, interruption and real GitHub LFS transfers remain untested.

A local Git-only fixture tested an unrelated main replacement, a truncated candidate, a valid switch via file rename and a subsequent fast-forward. A 20-byte bundle produced an empty clone that passed fsck. Checking for the expected refs prevented switching. All three valid states restored with matching refs and full fsck after moving the source aside. This was an isolated experiment without durability or DSM testing.

### Failure matrix for implementation

Inject access revocation, partial listings, renamed and reused names, forced pushes, tag moves, mass deletions, unchanged runs, empty repositories, missing LFS, disk exhaustion, corrupt bundles, conflicting jobs and termination before and after rename. In each case verify the previous point offline, assert the expected incident or result and scan artifacts and logs for a synthetic credential. Schedule periodic full checks and record the last successful verification separately from the last fetch.
