# OziGitBackup

A planned native Synology DSM 7.2+ package for backing up GitHub repositories. Owners should be able to recover Git history with standard tools after losing both GitHub access and the application.

**Status — local Storage Engine PoC complete.** This repository contains design documents and isolated Go experiments. There is no installable package yet. The stack and automatic rewrite handling are agreed. Storage layout and delivery scope remain under review.

## Start here

- [Product requirements](docs/requirements.md) define what must survive and what the product should do.
- [Current handoff](docs/status.md) lists open questions and the next task.
- [DSM and existing tools](docs/research/feasibility.md) distinguishes documented support from device tests.
- [Architecture](docs/architecture.md) compares stacks and describes deployment boundaries.
- [Recovery design](docs/recovery.md) covers automatic history rollover, selectable folders, external rsync and offline recovery.
- [Delivery plan](docs/roadmap.md) defines release gates.
- [Decision register](docs/decisions/README.md) records approval status.
- [Agent instructions](AGENTS.md) describe how to work in this repository.

The [combined mirror test](experiments/storage/combined.md) covers repeated crashes, storage failures, many branches and tags, offline restore and process memory. [ADR 0003](docs/decisions/0003-storage.md) proposes the next storage design.

The [restart and disk measurements](experiments/storage/results.md) cover forced process termination and synthetic Git workloads up to 1 GiB. The [storage experiment](experiments/storage/README.md) compares an incremental mirror with incident archives against full bundles. Ordinary file deletions do not trigger rollover. Historical LFS payloads must remain recoverable after rewrites.

The first target is manual SPK installation without Docker. Linux Compose deployment and additional Git providers are future options. Licensing is undecided.
