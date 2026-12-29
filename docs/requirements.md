# Product requirements

The owner needs independent recovery after losing email or account access, account suspension, compromise, accidental deletion or history damage. The first provider is GitHub. The [delivery plan](roadmap.md) proposes when each capability ships.

## Environment

The first deployment is Xpenology on Proxmox with DSM 7.2.2, two Btrfs volumes, external nightly rsync, Container Manager, HTTPS reverse proxy and local wildcard DNS. The Git package is installed. Git Server and Snapshot Replication are absent. Git LFS availability is unknown. The initial workload spans personal and organization repositories. Development uses an Apple Silicon M4 Pro MacBook Pro. See [device questions](status.md) before assuming compatibility.

## Acceptance contract

| ID | Required outcome |
| --- | --- |
| SAFE-1 | Deletion, loss of access, incomplete listings and authentication failures preserve all local points. A renamed repository keeps its history. A replacement with a different ID gets separate storage. |
| SAFE-2 | Detect observed history rewrites, mass branch or tag loss and tag changes. Keep the prior verified point, automatically switch to a complete verified replacement for the same repository, notify the owner and keep syncing against the new baseline without waiting for acknowledgment. Deleting a superseded point requires a separate explicit action. |
| SAFE-3 | Verify integrity periodically with Git fsck. Recover a selected point without the original account or application. Report missing components explicitly. |
| SAFE-4 | Run unprivileged with read-only GitHub permissions. Protect credentials at rest and exclude them from remote URLs, logs and backups. |
| DSM-1 | Manual SPK install, main menu icon, own web UI, Package Center start, stop and restart, boot startup, configuration-preserving upgrades and backups surviving uninstall. No required Docker runtime. Prefer a standalone SPK and explicitly declare any unavoidable package dependencies before installation. |
| DSM-2 | Integrate DSM authentication, authorization and system notifications. Support menu and dedicated HTTPS hostname access with equivalent authorization. |
| ACC-1 | Multiple accounts with fine-grained PATs, connection checks, expiry tracking, user and organization discovery for public and private repositories. Allow future GitHub Apps. |
| REP-1 | Select repositories, optionally include new ones, search, sort and filter by name, owner, visibility, status and fork. Show size, latest commit, last sync and result. Support individual manual runs. |
| GIT-1 | Initial mirror clone and incremental fetch of all available branches, tags and reachable history. Include Git LFS and wiki. |
| LFS-1 | Preserve all reachable historical LFS payloads across updates, file deletions and rewrites. Verify size and SHA-256. Never automatically prune. A missing required payload blocks activation. |
| API-1 | Archive repository metadata, issues and comments, pull requests and discussions, releases and assets. Distinguish export from recreation on a provider. |
| JOB-1 | Manual runs, multi-day and longer interval presets, cron, global and per-repository schedules, bounded configurable concurrency, conflict prevention, retries and rate-limit handling. |
| STORE-1 | Let the owner choose an authorized destination folder on either volume, including folders replicated by external nightly rsync. Keep recovery data portable and isolated from unrelated files. No built-in replication is needed now. |
| HIST-1 | Preserve Git history and incident versions. Offer date selection among captured points. Configurable automatic retention is deferred. Minimize storage and redundant SSD writes. Ordinary file deletions in fast-forward commits do not trigger rollover. Work without Btrfs. Evaluate optional Snapshot Replication and immutable snapshots. |
| REST-1 | Select and verify a point, export a Git bundle, download a source ZIP, restore locally or migrate to another account or Git server. |
| OPS-1 | Detailed level-filtered logs and operation history. Notify on failure, authentication issues, suspicious changes and low space. |
| UI-1 | English responsive interface, light and dark themes, status icons, progress for long operations and confirmation for destructive actions. |
| UI-2 | Dashboard shows total and protected repositories, storage size and trend, successes and failures, last and next runs, recent activity and Backup Now. |
| EXT-1 | Keep provider and deployment boundaries open to GitLab, Bitbucket, Gitea, Forgejo, Azure DevOps, generic Git, Linux Compose, multiple NAS platforms and automated GitHub releases. |

Proposed navigation covers Dashboard, Repositories, Accounts, Backup Jobs, Restore, History, Logs and Settings. HeroUI and Tailwind are part of the accepted stack.

Recovery covers data actually exposed and captured before an incident. A Git mirror cannot recover hidden or already unreachable objects. Provider records, LFS payloads, wiki and external submodule repositories have separate coverage. Do not claim full coverage from a successful Git fetch.
