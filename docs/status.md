# Current handoff

**Phase 1 — Storage Engine PoC in progress.** The updated owner brief is captured in [requirements](requirements.md). Stack and automatic rollover are accepted. Storage format, license and final MVP boundary remain open. No application code exists.

## Evidence so far

- [Desk research](research/feasibility.md) covers DSM 7.2.2 documentation and upstream tools. No SPK has been built or installed.
- A [synthetic Git drill](recovery.md#local-evidence) recovered the original refs after a forced update and deletions. A second local drill recovered both unrelated histories and their LFS payloads from a replica. GitHub and DSM remain untested.
- The [decision register](decisions/README.md) records two accepted decisions. A local Git-only rollover drill also tested a truncated candidate and subsequent forward progress.
- The [storage experiment](../experiments/storage/README.md) passed incident bundle, rename and per-change bundle cases on macOS, including historical LFS checkout. Linux reflink was skipped. Physical SSD writes and crash safety remain unmeasured.

## Next task

Extend the synthetic test with persisted manifests and restart injection before and after the active switch. Verify recovery without in-memory state, including the two-rename gap. Measure peak staging space and later test Linux reflinks on a supported filesystem. Keep weekly scheduling and administrator-only access as proposed defaults.

First target reported by the owner: Xpenology on Proxmox presenting as DS920+, DSM 7.2.2-72806 Update 3, QEMU with 8 vCPUs and 23.6 GB RAM. SSH is available. Both volumes use SSD storage and Btrfs with roughly 1 TB and 1.2 TB free at observation. The intended backup folder falls under the existing nightly source tree. The one-way rsync job uses --del. Do not change it. DSM shows Git installed, with version, helpers and LFS unverified. Git Server and Snapshot Replication are absent. Expect 20–30 personal and organization repositories, 1–3 using LFS, potentially over 1 GB each. Typical runs every 2–7 days or less often. Both DSM menu and a dedicated HTTPS hostname are desired.

Open checks before device validation

| Input | Why it matters |
| --- | --- |
| Actual guest architecture and DSM package platform | Toolchain, package metadata and worker budget |
| Folder permissions, quota and scheduling overlap | Recovery path, capacity and optional protection |
| Actual Git and LFS sizes, change rate and acceptable loss window | Full bundle feasibility and retention sizing |
| Intended DSM users and hostname session flow | Authorization rules and reverse proxy testing |

See [phase 1](roadmap.md). Device tests require separate authorization.
