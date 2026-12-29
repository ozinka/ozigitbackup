# 0002 — Automatic history rollover

Accepted 2026-12-29. The owner explicitly requested continued unattended backups after a rewrite and later manual housekeeping.

Preserve the previous verified state, automatically activate a complete verified replacement for the same repository and use it for subsequent comparisons. Report the incident. Acknowledgment only dismisses an alert. Deletion is a separate explicit action. Never let a remote event discard an archive. External nightly mirroring provides disk redundancy only.

Waiting for manual promotion would stall scheduled work. Renaming the active directory before fetching creates a gap if the fetch fails. Prefer a staged capture and atomic switch. The subsequent [storage decision](0003-storage.md) specifies the physical format. Test consecutive rewrites, incomplete captures, restart and independent recovery as described in [recovery](../recovery.md). Revisit the implementation if archives cannot survive publication failures.
