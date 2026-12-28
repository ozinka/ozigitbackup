# Current handoff

**Phase 0 — awaiting owner review.** The initial brief is captured in [requirements](requirements.md). No stack, storage format, license or MVP boundary has been approved. No application code exists.

## Evidence so far

- [Desk research](research/feasibility.md) covers DSM 7.2.2 documentation and upstream tools. No SPK has been built or installed.
- A [synthetic Git drill](recovery.md#local-evidence) recovered the original refs after a forced update and deletions. It did not exercise GitHub, LFS or DSM.
- The [proposal register](decisions/README.md) links the choices for review. No accepted decisions yet.

## Next task

Review P1–P3 with the owner. Record each outcome separately. Before the first device experiment, collect the following without credentials or serial numbers.

| Input | Why it matters |
| --- | --- |
| NAS model, CPU/platform, RAM and exact DSM build | Toolchain, package metadata and worker budget |
| Destination filesystem, free space, shared-folder ACL and snapshot availability | Recovery path, capacity and optional protection |
| Approximate repository count, largest Git and LFS sizes, change rate and recovery window | Full bundle feasibility and retention sizing |
| Intended DSM users and access route | Authorization rules and reverse proxy testing |

After approval, follow [phase 1](roadmap.md). Replace this handoff as work progresses.
