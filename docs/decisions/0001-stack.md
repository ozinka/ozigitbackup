# 0001 — Native package stack

Accepted 2026-12-29. The owner endorsed the proposed Go stack and prefers a self-contained SPK with explicit prerequisites if unavoidable.

Use Go with net/http and slog, an embedded React and TypeScript UI built with Vite, HeroUI and Tailwind, SQLite, Git CLI, Git LFS, GitHub REST and a Go scheduler with cron support. Use Go tests, Playwright and GitHub Actions. Go fits the subprocess-heavy workload and simplifies distribution. Rust remains an option if resource measurements warrant it. Python adds an interpreter deployment concern. No development cost advantage has been measured.

Prefer private, pinned Git and LFS builds with their required helpers. Verify licensing, update ownership, size, HTTPS and LFS on a clean target without optional packages. If an external dependency proves necessary, document and declare it before installation. See [architecture](../architecture.md). Revisit if the target cannot support this packaging strategy.
