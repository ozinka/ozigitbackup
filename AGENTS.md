# Working on OziGitBackup

Talk to the owner in Ukrainian, including when voice transcription appears in another language. Write code, comments, documentation, UI, tests and commit messages in English.

## Before changing anything

1. Read [current state](docs/status.md), [requirements](docs/requirements.md) and the [decision register](docs/decisions/README.md). Inspect the working tree and any narrower instructions. Respect unrelated edits.
2. Follow the links relevant to the change. Use [feasibility](docs/research/feasibility.md) for DSM or dependencies, [architecture](docs/architecture.md) for interfaces, [recovery](docs/recovery.md) for stored data and [roadmap](docs/roadmap.md) for scope.
3. Identify the requirement IDs, acceptance checks and unresolved assumptions. Explicit owner instructions take precedence. Flag conflicts with data safety before making changes.
4. The stack and automatic rollover are accepted. The local Storage Engine PoC is complete. Follow [accepted ADR 0003](docs/decisions/0003-storage.md). The current phase covers a self-contained [DSM SPK probe](experiments/spk/README.md). Keep it separate from production data. Run its build and host tests after package changes. Distinguish host validation from actual DSM results. Keep tests under experiments/storage isolated from real repositories and NAS shares. Use generated data only. Obtain owner approval before product implementation, scaffolding frameworks or adding runtime dependencies.

## Non-negotiable invariants

- Remote changes, missing permissions and incomplete discovery never authorize deletion of local recovery points. Keep verified history independent of mutable mirrors. Default to preserving data on ambiguity.
- Protect the previous state before automatically activating a verified rewrite. Never run automatic Git LFS prune. Preserve payloads referenced by any current or archived history. Test historical LFS recovery even after deletion in a later commit.
- Require offline recovery with standard Git and documented sidecars. Never depend solely on SQLite, GitHub, the service or Btrfs for recovery.
- Use least privilege. Never include tokens in URLs, arguments, logs, fixtures, backup data or commits. Never execute repository content. Use disposable repositories for destructive tests.
- Keep dependencies small. Document purpose, license, supported NAS architectures and resource impact before adoption. Do not assume an installed Git, LFS, Docker or a particular filesystem.
- Use local validation whenever possible. Do not deploy to a NAS, publish a release or push changes without authorization.

## Finish each task

- Run the relevant checks. For documentation check local links, whitespace and consistency of approval states. For storage changes run go vet and uncached Go tests with the race detector from experiments/storage, including the offline drill and failure cases. See [combined tests](experiments/storage/combined.md) and [capacity tests](experiments/storage/results.md) for opt-in resource measurements. Report the checks, sizes and platforms tested and what remains unverified.
- Update affected requirements, design, tests and README together. Change this file when working conventions change. Record durable decisions with rationale and explicit approval evidence. Keep proposals separate.
- Replace stale information in the handoff with current blockers, evidence and one actionable next step. Never store secrets, personal account data or raw chat transcripts in project context.
