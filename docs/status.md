# Current handoff

**Phase 1 — native SPK PoC built locally.** Stack, automatic rollover and [ADR 0003](decisions/0003-storage.md) are accepted. P3 remains pending. No production backup service exists.

## Evidence and limits

- The [SPK probe](../experiments/spk/README.md) builds versions 0.1.0-1 and 0.1.0-2 for Linux x86_64. The Go lifecycle and identity tests, static package verification and JavaScript state tests ran on macOS. No DSM install has been performed. Generated artifacts are ignored under dist.
- [Combined results](../experiments/storage/combined.md) cover repeated SIGKILL on one store, journal recovery, ENOSPC injection, damaged manifests, Git and LFS corruption, 1,002 refs and independent restore. The workload compares memory for one sync worker and its process group.
- [Capacity and restart comparison](../experiments/storage/results.md) covers the alternative publication protocols on macOS and Git data through 1 GiB. Keep one worker until the NAS memory budget is validated.
- [DSM research](research/feasibility.md) is documentation only. No NAS access or live GitHub backup was used. Btrfs, shared-folder permissions, real disk exhaustion, interrupted rsync, power loss, physical SSD writes, GitHub-specific discovery and large LFS transfers remain untested.

## Next task

Collect the owner’s [manual install and upgrade results](../experiments/spk/README.md) on the first guest. Check the actual platform, package start, menu icon, CGI administrator access, denied access, start counter continuity and boot behavior. Record observed failures before expanding the probe. No notifications, separate hostname login or repository access are included. Keep weekly scheduling as a proposed default.

First target reported by the owner: Xpenology on Proxmox presenting as DS920+, DSM 7.2.2-72806 Update 3, QEMU with 8 vCPUs and 23.6 GB RAM. SSH is available. Both volumes use SSD storage and Btrfs with roughly 1 TB and 1.2 TB free at observation. The intended backup folder falls under the existing nightly source tree. The one-way rsync job uses --del. Do not change it. DSM shows Git installed, with version, helpers and LFS unverified. Git Server and Snapshot Replication are absent. Expect 20–30 personal and organization repositories, 1–3 using LFS, potentially over 1 GB each. Typical runs every 2–7 days or less often. Both DSM menu and a dedicated HTTPS hostname are desired.

Open checks before device validation

| Input | Why it matters |
| --- | --- |
| Actual guest architecture and DSM package platform | Toolchain, package metadata and worker budget |
| Folder permissions, quota and scheduling overlap | Recovery path, capacity and optional protection |
| Actual Git and LFS sizes, change rate and acceptable loss window | Full bundle feasibility and retention sizing |
| Intended DSM users and hostname session flow | Authorization rules and reverse proxy testing |

See [phase 1](roadmap.md). Device tests require separate authorization.
