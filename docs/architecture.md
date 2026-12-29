# Architecture and stack P1

**[Stack accepted](decisions/0001-stack.md).** The proposed design uses a modular Go service with an embedded static UI, SQLite catalog and supervised Git and Git LFS processes. The SPK also needs DSM integration files and verified runtime tools. Prefer private, versioned Git and Git LFS executables with absolute paths and isolated helpers. Test on a clean guest and with the existing Git package installed. Never silently fall back to PATH. If required, name external packages and minimum versions in the installer and declare them in [DSM INFO install_dep_packages](https://help.synology.com/developer-guide/synology_package/INFO_optional_fields.html). Check capabilities under the package identity before starting jobs.

## Stack comparison

| Candidate | Fit | Cost to validate |
| --- | --- | --- |
| Go | Standard HTTP, embedding, subprocess supervision and bounded concurrency fit an I/O-heavy service. | Compare a pure Go SQLite driver with a native build for size, memory, maintenance and cross-compilation. Measure GC and cancellation under load. |
| Rust | Strong ownership model, explicit error handling and fine control over memory. Good alternative under tight RAM limits. | Compare target linking, SQLite build and async process cleanup. More integration choices for HTTP and scheduling. |
| Python | Fast iteration on GitHub exports, built-in SQLite bindings and mature libraries. | Package or require a compatible interpreter and dependencies per platform. Validate startup, RAM and update compatibility. |

These are engineering expectations. Benchmark peak RSS of the whole process tree, CPU, elapsed time, temporary storage and SPK size on the same Git and LFS fixture before choosing based on performance. Git repacking may dominate. Begin with one worker. Budget for Git subprocesses using the [combined measurements](../experiments/storage/combined.md) and verify limits on the target guest.

Use React and TypeScript with HeroUI and Tailwind for the requested controls and themes. Build assets in CI and serve locally without Node on DSM. Compare production asset size and accessibility with simpler components before locking dependencies. Select one cron parser only after defining timezone, DST and missed-run tests.

## Boundaries and data flow

1. A DSM-origin gateway authenticates each request and enforces an explicit allowlist, origin checks and CSRF protection for mutations. Forward to a private service socket with restricted permissions. Verify the gateway identity and socket ACL on DSM. Ignore client identity headers. Propose administrator-only access initially. Test both DSM menu and dedicated HTTPS origin. If the second origin cannot authenticate safely, redirect to the authenticated DSM entry point and report direct hostname access as pending. Future Compose needs its own auth adapter.
2. The service owns settings, job state, events and a rebuildable point index in local SQLite. Take a migration backup before upgrades. Keep credentials outside the catalog behind a secret interface. Restrict key access to the package identity and use established authenticated encryption. Local keys cannot protect against NAS root compromise.
3. Use separate read-only connections per resource owner, including organizations, from the first release. The GitHub adapter discovers stable repository IDs and returns sanitized clone coordinates, capabilities and access status. Keep Git transport separate from API exporters. Never use mutable names as storage keys. Isolate credentials by account and deduplicate jobs for the same provider host and repository ID.
4. Manual and scheduled runs enter one bounded queue. Serialize publication, restore and retention per repository with a process-safe lock. Coalesce duplicate triggers. Offer manual, every 2 or 3 days, weekly, every 2 weeks, monthly and custom interval or cron. Anchor intervals to a persisted start date and local wall time across month boundaries. Show the next run. Skip duplicate DST runs, advance through gaps and coalesce missed occurrences into one catch-up. Manual runs leave the schedule unchanged. Cancel child process trees on stop. Reconcile abandoned staging and committed manifests on restart.
5. Git runs with fixed argument lists, isolated configuration, disabled interactive prompts and hooks, no checkout and no recursive submodules. Scope an ephemeral credential helper to the approved HTTPS host and repository. Reject untrusted redirects and LFS endpoint overrides. Keep secrets out of argv, persistent helpers, diagnostic traces and raw error output. Test with a synthetic canary.
6. The folder picker exposes approved roots on either volume. Start with a default root and optional per-repository override. Refuse overlapping roots, symlink escapes, missing mounts and silent moves. Changing the target must preserve the baseline and old location until verified migration. The [storage decision](decisions/0003-storage.md) journals compatible updates and uses atomic CURRENT replacement for verified rollovers. The service reports per-component results and sends sanitized events through the DSM adapter. Restore defaults to a fresh destination. Any future remote write requires separate authorization and destination credentials.

## Planned source layout after approval

| Path | Responsibility |
| --- | --- |
| cmd/ozigitbackup | Process lifecycle and embedded assets |
| internal/provider/github, internal/git | Discovery, API export and Git transport |
| internal/jobs, internal/catalog | Queue, scheduler, locking and SQLite migrations |
| internal/backup, internal/restore, internal/storage | Policy, verification, point format and recovery |
| internal/httpapi, internal/platform/dsm | API, identity, secrets and notifications |
| web, packaging/synology, deploy/compose | UI and deployment adapters |
| tests/fixtures, tests/integration | Generated repositories and failure drills |

Keep the core independent of DSM paths and GitHub response types. Introduce interfaces at platform and provider boundaries as needed.
