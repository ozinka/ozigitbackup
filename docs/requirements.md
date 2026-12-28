# Product requirements

The owner needs independent recovery after losing email or account access, account suspension, compromise, accidental deletion or history damage. The first provider is GitHub. The [delivery plan](roadmap.md) proposes when each capability ships.

## Environment

Synology NAS with DSM 7.2, Container Manager, HTTPS reverse proxy and local wildcard DNS. Development uses an Apple Silicon M4 Pro MacBook Pro. See [device questions](status.md) before assuming compatibility.

## Acceptance contract

| ID | Required outcome |
| --- | --- |
| SAFE-1 | Deletion, loss of access, incomplete listings and authentication failures preserve all local points. A renamed repository keeps its history. A replacement with a different ID gets separate storage. |
| SAFE-2 | Detect force pushes, mass branch or tag loss and tag changes. Preserve the previous state and allow suspicious changes to be paused for manual review. |
| SAFE-3 | Verify integrity periodically with Git fsck. Recover a selected point without the original account or application. Report missing components explicitly. |
| SAFE-4 | Run unprivileged with read-only GitHub permissions. Protect credentials at rest and exclude them from remote URLs, logs and backups. |
| DSM-1 | Manual SPK install, main menu icon, own web UI, Package Center start, stop and restart, boot startup, configuration-preserving upgrades and backups surviving uninstall. No required Docker runtime. |
| DSM-2 | Integrate DSM authentication, authorization and system notifications. |
| ACC-1 | Multiple accounts with fine-grained PATs, connection checks, expiry tracking, user and organization discovery for public and private repositories. Allow future GitHub Apps. |
| REP-1 | Select repositories, optionally include new ones, search, sort and filter by name, owner, visibility, status and fork. Show size, latest commit, last sync and result. Support individual manual runs. |
| GIT-1 | Initial mirror clone and incremental fetch of all available branches, tags and reachable history. Include Git LFS and wiki. |
| API-1 | Archive repository metadata, issues and comments, pull requests and discussions, releases and assets. Distinguish export from recreation on a provider. |
| JOB-1 | Manual and cron runs, global and per-repository schedules, bounded configurable concurrency, conflict prevention, retries and rate-limit handling. |
| HIST-1 | Preserve previous versions, restore by date, configure retention and minimize storage use. Work without Btrfs. Evaluate optional Snapshot Replication and immutable snapshots. |
| REST-1 | Select and verify a point, export a Git bundle, download a source ZIP, restore locally or migrate to another account or Git server. |
| OPS-1 | Detailed level-filtered logs and operation history. Notify on failure, authentication issues, suspicious changes and low space. |
| UI-1 | English responsive interface, light and dark themes, status icons, progress for long operations and confirmation for destructive actions. |
| UI-2 | Dashboard shows total and protected repositories, storage size and trend, successes and failures, last and next runs, recent activity and Backup Now. |
| EXT-1 | Keep provider and deployment boundaries open to GitLab, Bitbucket, Gitea, Forgejo, Azure DevOps, generic Git, Linux Compose, multiple NAS platforms and automated GitHub releases. |

Proposed navigation covers Dashboard, Repositories, Accounts, Backup Jobs, Restore, History, Logs and Settings. HeroUI and Tailwind are preferred candidates pending stack review.

Recovery covers data actually exposed and captured before an incident. A Git mirror cannot recover hidden or already unreachable objects. Provider records, LFS payloads, wiki and external submodule repositories have separate coverage. Do not claim full coverage from a successful Git fetch.
