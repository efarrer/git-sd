# CLAUDE.md — git-sd

See [AGENTS.md](AGENTS.md) for project-specific layout, invariants, and commands.

## General Repository Conventions

- **Authoritative Pi & macOS workflow:** All `/Users/evan.farrer/Raspberrypi/*` folders are SSHFS mounts of `pi@raspberrypi`. Run `git`, `go`, and `systemctl` commands via `ssh pi@raspberrypi` in the Pi's authoritative directory; run Android/Gradle builds on macOS via `make` (local staging/caching).
- **Docs-first efficiency:** Do not read full `SPEC.md`, `DESIGN.md`, `TASKS.md`, or `BUGS.md` upfront. Search only relevant sections on demand, update `SPEC.md`/`DESIGN.md` before changing behavior or APIs, and open `TASKS.md`/`BUGS.md` only when updating tracking.
- **Dependencies & CI (Renovate + GitHub Actions):**
  - Dependency updates are managed by **Renovate** via `renovate.json` extending the shared preset `github>efarrer/renovate-config` (weekly grouped minor/patch PRs, 7-day `minimumReleaseAge` cooldown, isolated major updates).
  - Pull requests and pushes are verified by **GitHub Actions** in `.github/workflows/ci.yml`.
  - When bootstrapping a new project from this `CLAUDE.md`, copy `renovate.json` verbatim and add a matching `.github/workflows/ci.yml` running the project's Go/Android/JS unit tests.
