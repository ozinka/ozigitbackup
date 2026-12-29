# Current handoff

**Phase 1 — local Storage Engine PoC complete.** The owner approved the stack and automatic rollover. [ADR 0003](decisions/0003-storage.md) proposes the storage format. P2 and P3 remain pending. No installable SPK or production backup service exists.

## Evidence and limits

- [Combined results](../experiments/storage/combined.md) cover repeated SIGKILL on one store, journal recovery, ENOSPC injection, damaged manifests, Git and LFS corruption, 1,002 refs and independent restore. The workload compares memory for one sync worker and its process group.
- [Capacity and restart comparison](../experiments/storage/results.md) covers the alternative publication protocols on macOS and Git data through 1 GiB. Keep one worker until the NAS memory budget is validated.
- [DSM research](research/feasibility.md) is documentation only. No NAS access or live GitHub backup was used. Btrfs, shared-folder permissions, real disk exhaustion, interrupted rsync, power loss, physical SSD writes, GitHub-specific discovery and large LFS transfers remain untested.

## Next task

Review P2 with the owner before adopting the format. The next technical milestone is an isolated native SPK feasibility test. Verify the guest platform, prepare the build environment and confirm authorization before any NAS deployment. Keep weekly scheduling and administrator-only access as proposed defaults.

First target reported by the owner: Xpenology on Proxmox presenting as DS920+, DSM 7.2.2-72806 Update 3, QEMU with 8 vCPUs and 23.6 GB RAM. SSH is available. Both volumes use SSD storage and Btrfs with roughly 1 TB and 1.2 TB free at observation. The intended backup folder falls under the existing nightly source tree. The one-way rsync job uses --del. Do not change it. DSM shows Git installed, with version, helpers and LFS unverified. Git Server and Snapshot Replication are absent. Expect 20–30 personal and organization repositories, 1–3 using LFS, potentially over 1 GB each. Typical runs every 2–7 days or less often. Both DSM menu and a dedicated HTTPS hostname are desired.

Open checks before device validation

| Input | Why it matters |
| --- | --- |
| Actual guest architecture and DSM package platform | Toolchain, package metadata and worker budget |
| Folder permissions, quota and scheduling overlap | Recovery path, capacity and optional protection |
| Actual Git and LFS sizes, change rate and acceptable loss window | Full bundle feasibility and retention sizing |
| Intended DSM users and hostname session flow | Authorization rules and reverse proxy testing |

See [phase 1](roadmap.md). Device tests require separate authorization.
