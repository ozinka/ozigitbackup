# Delivery proposal P3

Every phase has an exit check. Deferred capabilities remain in [requirements](requirements.md).

## 0. Context and decisions

Review P1–P3, confirm the first NAS target and collect sizing data. Record decisions before product implementation. No deployment or license choice is implied.

## 1. Feasibility experiments

- **DSM-1, DSM-2, SAFE-4.** On one agreed model, install an unprivileged test SPK. Prove DSM session validation, denied unauthorized requests, notification delivery, menu launch, lifecycle, reboot, upgrade and shared-folder persistence after uninstall.
- **GIT-1, SAFE-1–3, HIST-1.** Use generated Git and LFS fixtures. Complete the [recovery drill](recovery.md), simulate failures and measure peak memory, disk and elapsed time. Compare storage alternatives if projected retention cannot fit.

Exit when both experiments pass or the owner agrees to a revised design. Publish no compatibility claim beyond tested builds.

## 2. First usable native MVP

- One read-only fine-grained token, connection and expiry status, paginated discovery in its scope, explicit selection and stable IDs (ACC-1, REP-1).
- Manual and global cron runs with one worker, overlap protection, bounded retries and rate handling (JOB-1).
- Git history and LFS, minimal identity metadata, review queue, retained points, periodic integrity checks and offline bundle plus LFS recovery (GIT-1, HIST-1, REST-1, SAFE-1–4).
- English web UI with status summary, Backup Now, repository list, point selection, export, job history, settings and DSM alerts (UI-1–2, OPS-1, DSM-1–2).

Exit with a documented clean install and offline recovery by a second operator using only the shared folder and standard tools. Prove that uninstall leaves backups usable and no credential canary leaks. Label wiki, GitHub API records and automated expiration as unavailable.

## 3. Broader coverage

Add multiple accounts and organizations, opt-in auto-inclusion, filters, configurable concurrency, schedule overrides, wiki, API exports and assets. Complete dashboard trends, themes, progress, log filters, ZIP and local restore. Add previewed retention and tested garbage collection. Verify pagination, partial exports, conflicts, DST and recovery of each component (ACC-1 through OPS-1 as applicable, API-1, UI-1–2).

## 4. Distribution and extensions

Test explicit migration to a fresh server with separate credentials. Evaluate optional snapshots, GitHub Apps, Compose authentication and other providers. Expand the tested NAS matrix. Automate GitHub Actions builds, dependency notices, checksums and authorized Releases after licensing and redistribution review (EXT-1, REST-1).
