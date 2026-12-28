# Recovery design P2

**Proposed safety model.** Treat GitHub as potentially hostile and the NAS operator as trusted. A [mirror](https://git-scm.com/docs/git-clone#Documentation/git-clone.txt---mirror) is a disposable fetch cache. Remote updates can overwrite refs. Each published point must remain recoverable after deleting the cache, catalog and credentials.

## Point format

Use a user-selected shared folder outside package ownership. Partition by provider, host and stable repository ID. Under each repository keep the following.

- `points/<utc>-<unique-id>/` holds a versioned JSON manifest, sorted `refs.txt` from `git show-ref --head`, a separate symbolic HEAD record and a self-contained [Git bundle](https://git-scm.com/docs/git-bundle) for a changed Git state.
- `objects/lfs/<sha256>` holds verified LFS payloads once per repository. Include the exact OIDs, sizes and relative paths in each manifest. Future assets can use a similar pool.
- `staging/` holds incomplete writes on the same filesystem. Quarantine is separate from approved points. A volatile cache may be rebuilt elsewhere.

Record start and finish UTC times, repository identity, display name, Git object format, component coverage, byte sizes, SHA-256 checksums and verification result. Use relative paths validated beneath the root. Store no credentials or authenticated URLs. Source files may already contain sensitive data. Protect the entire share. Checksums detect corruption but cannot establish authenticity against an attacker controlling the NAS.

## Capture and publish

1. Lock by stable identity. Check mount identity, permissions, free space and quota. If a known repository loses access or disappears, record an incident and leave every point untouched. On incomplete pagination never infer deletion.
2. Start with `git clone --mirror` from a clean URL. Fetch incrementally into the disposable cache. Pruning is allowed only there after checking that the previous approved point exists independently. Reject shallow or partial history. Capture remote default branch separately and check ref stability across the run. Retry boundedly on drift.
3. Compare the complete candidate with the last approved manifest. Check branch ancestry with `git merge-base --is-ancestor` using both histories and replacement objects disabled. Missing evidence is inconclusive. Hold any non-fast-forward, deleted branch, deleted or moved tag, unexpected identity change or inconclusive comparison. Group mass changes in one alert with counts and a ref diff. Bind approval to the exact candidate digest and baseline. A new candidate requires new review. Approval never deletes the baseline.
4. For a changed nonempty ref set create `git bundle create <path> --all` from the isolated mirror. Reject prerequisite bundles. Verify in an empty repository, clone independently, run `git fsck --full` and compare all refs and HEAD. Handle an initially empty repository with an explicit empty manifest and unborn HEAD. A formerly populated repository becoming empty triggers review.
5. For LFS use [git lfs fetch --all](https://manpages.debian.org/trixie/git-lfs/git-lfs-fetch.1.en.html) against the validated endpoint. Enumerate reachable pointer OIDs across history and verify every payload by size and hash. A missing object blocks complete status. Keep diagnostic Git-only data separate. Future wiki and API exports need independent timestamps and coverage because Git and REST have no shared transaction.
6. Persist verified objects first. Flush files and directories, publish the complete staged directory by atomic rename to a new name and sync its parent before indexing in SQLite. Verify filesystem behavior on the target. Recover a lost index by scanning manifests. Ignore unfinished staging. Never overwrite an existing point. On failure or low space stop and alert.
7. Record unchanged successful checks against the existing point when refs, HEAD and covered components match and remain valid. Resolve a date to the latest verified observation at or before it. Show observation time, gaps, component coverage and pending reviews.

## Retention and capacity

Initially disable automatic expiration. Keep the latest verified point, pinned points, unresolved incidents and pre-incident baselines protected. Suspend expiration on access loss, integrity errors or missing repositories. Later offer daily, weekly and monthly buckets with a preview, explicit policy activation, grace period and audit record. Remote activity must never trigger emergency deletion. Rate-limit capture and reserve free space to contain storage exhaustion.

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

Apple Git 2.54.0 restored a synthetic repository from a full bundle after an orphan replacement of main, branch deletion, annotated tag deletion and pruning the cache. Both original and cache paths were moved aside. Empty-repository bundle verification, mirror clone, full fsck, ref comparison and symbolic HEAD inspection passed. No LFS, DSM, network isolation or crash durability test was performed.

### Failure matrix for implementation

Inject access revocation, partial listings, renamed and reused names, forced pushes, tag moves, mass deletions, unchanged runs, empty repositories, missing LFS, disk exhaustion, corrupt bundles, conflicting jobs and termination before and after rename. In each case verify the previous point offline, assert the expected incident or result and scan artifacts and logs for a synthetic credential. Schedule periodic full checks and record the last successful verification separately from the last fetch.
