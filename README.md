# OziGitBackup

A planned native Synology DSM 7.2+ package for backing up GitHub repositories. Owners should be able to recover Git history with standard tools after losing both GitHub access and the application.

**Status — design review.** This repository contains requirements, research and proposals. There is no installable package yet. Architecture and technology choices await owner approval.

## Start here

- [Product requirements](docs/requirements.md) define what must survive and what the product should do.
- [Current handoff](docs/status.md) lists open questions and the next task.
- [DSM and existing tools](docs/research/feasibility.md) distinguishes documented support from device tests.
- [Architecture proposal](docs/architecture.md) compares stacks and describes deployment boundaries.
- [Recovery design](docs/recovery.md) explains versioning, retention and an offline recovery drill.
- [Delivery plan](docs/roadmap.md) defines release gates.
- [Decision register](docs/decisions/README.md) records approval status.
- [Agent instructions](AGENTS.md) describe how to work in this repository.

The first target is manual SPK installation without Docker. Linux Compose deployment and additional Git providers are future options. Licensing is undecided.
