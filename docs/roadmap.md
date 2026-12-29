# Delivery proposal P3

Every phase has an exit check. Deferred capabilities remain in [requirements](requirements.md).

## 0. Context and decisions

Apply the accepted stack and rollover policy, apply P2 and review P3, verify the guest package platform and collect sizing data. Record decisions before product implementation. No deployment or license choice is implied.

## 1. Feasibility experiments

- **Storage Engine, local experiments complete (GIT-1, LFS-1, SAFE-1–3, HIST-1).** Review the [combined results](../experiments/storage/combined.md) and [accepted P2 decision](decisions/0003-storage.md). Production readiness requires further device tests.
- **DSM-1, DSM-2, SAFE-4.** The [standalone SPK probe](../experiments/spk/README.md) is built locally. Validate installation and upgrade on the agreed guest. Prove DSM session validation, denied unauthorized requests, notification delivery, menu launch, lifecycle, reboot, upgrade and shared-folder persistence after uninstall.
- **Storage validation on DSM, pending.** Use disposable fixtures to repeat the [recovery drill](recovery.md), measure memory under NAS limits and validate actual quota errors and power-loss durability. Test both volume choices, missing mounts, interrupted rsync and a restore solely from the replica (STORE-1). Compare end-to-end SSD write costs for rename plus replacement, reflink where available and incident bundles versus full bundles on every change.

Exit when the DSM package and storage checks pass or the owner agrees to a revised design. Publish no compatibility claim beyond tested builds.

## 2. First usable native MVP

- Read-only fine-grained connections for personal and organization repositories, connection and expiry status, paginated discovery in its scope, explicit selection and stable IDs (ACC-1, REP-1).
- Manual runs, multi-day presets and global cron with one worker, overlap protection, bounded retries and rate handling (JOB-1).
- Git history and LFS, minimal identity metadata, selectable folder, automatic verified rollover, incident alerts and separately confirmed archive deletion (STORE-1), retained points, periodic integrity checks and offline bundle plus LFS recovery (GIT-1, HIST-1, REST-1, SAFE-1–4).
- English web UI with status summary, Backup Now, repository list, point selection, export, job history, settings, DSM alerts and secure access from the menu and dedicated hostname (UI-1–2, OPS-1, DSM-1–2).

Exit with a documented clean install and offline recovery by a second operator using only the shared folder and standard tools. Prove that uninstall leaves backups usable and no credential canary leaks. Exclude tree deletion heuristics for ordinary commits. Defer wiki, extended GitHub API records and automatic expiration. Omit built-in replication controls. Never indicate that an external replica succeeded without evidence.

## 3. Broader coverage

Add opt-in auto-inclusion, filters, configurable concurrency, schedule overrides, wiki, API exports and assets. Complete dashboard trends, themes, progress, log filters, ZIP and local restore. Add previewed retention and tested garbage collection. Verify pagination, partial exports, conflicts, DST and recovery of each component (ACC-1 through OPS-1 as applicable, API-1, UI-1–2).

## 4. Distribution and extensions

Test explicit migration to a fresh server with separate credentials. Evaluate optional snapshots, GitHub Apps, Compose authentication and other providers. Expand the tested NAS matrix. Automate GitHub Actions builds, dependency notices, checksums and authorized Releases after licensing and redistribution review (EXT-1, REST-1).
