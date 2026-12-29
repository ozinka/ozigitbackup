# OziGitBackup

A planned native Synology DSM 7.2+ package for backing up GitHub repositories. Owners should be able to recover Git history with standard tools after losing both GitHub access and the application.

**Status — Storage Engine proof of concept.** This repository contains requirements, research and proposals. There is no installable package yet. The stack and automatic rewrite handling are agreed. Storage layout and delivery scope remain under review.

## Start here

- [Product requirements](docs/requirements.md) define what must survive and what the product should do.
- [Current handoff](docs/status.md) lists open questions and the next task.
- [DSM and existing tools](docs/research/feasibility.md) distinguishes documented support from device tests.
- [Architecture](docs/architecture.md) compares stacks and describes deployment boundaries.
- [Recovery design](docs/recovery.md) covers automatic history rollover, selectable folders, external rsync and offline recovery.
- [Delivery plan](docs/roadmap.md) defines release gates.
- [Decision register](docs/decisions/README.md) records approval status.
- [Agent instructions](AGENTS.md) describe how to work in this repository.

The [storage experiment](experiments/storage/README.md) compares an incremental mirror with incident archives against full bundles. Ordinary file deletions do not trigger rollover. Historical LFS payloads must remain recoverable after rewrites.

The first target is manual SPK installation without Docker. Linux Compose deployment and additional Git providers are future options. Licensing is undecided.
