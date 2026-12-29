# 0003 — Incremental mirror with atomic version selection

Accepted 2026-12-29. After reviewing the local experiments the owner explicitly approved ADR-0003 and requested the native SPK PoC. This format implements [automatic rollover](0002-rollover.md). Device validation remains outstanding.

## Choice

Maintain an isolated fetch cache and independent bare Git repositories under stable version directories. Select one by a small CURRENT file. Keep a portable manifest per version and a shared per-repository LFS pool. On an ordinary fast-forward, journal the intended state, fetch atomically from the checked cache and reconcile the manifest. On a rewrite or loss of refs, build and verify a new version, switch CURRENT by same-filesystem rename and retain the prior version. Keep Git bundle export for portability.

## Evidence and tradeoffs

The [combined experiment](../../experiments/storage/combined.md) demonstrated repeated restarts and offline recovery without a two-rename gap. In the [comparison](../../experiments/storage/results.md), generating full bundles per change bought extra recovery dates at higher disk cost. An incident-only bundle required a verification clone. Reflink remains optional and unverified on DSM.

This design preserves pre-incident versions. It does not guarantee a separate point for every ordinary run. Current refs and the manifest require reconciliation because a Git ref transaction cannot also replace a JSON file. A shared LFS object can affect several versions if damaged. Never prune by remote reachability.

## Revisit before shipping

Validate durability through power loss, real quota failures, large LFS streams, full ref coverage, interrupted replication and memory pressure on the target. Reconsider per-change snapshots if exact date recovery becomes mandatory. Reconsider the Git execution profile if memory use exceeds the device budget.
