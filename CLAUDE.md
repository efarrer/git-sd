# CLAUDE.md — git-sd

See [AGENTS.md](AGENTS.md) for project-specific layout, invariants, and commands.

## General Repository Conventions

- **Authoritative Pi & macOS workflow:** All `/Users/evan.farrer/Raspberrypi/*` folders are SSHFS mounts of `pi@raspberrypi`. Run `git`, `go`, and `systemctl` commands via `ssh pi@raspberrypi` in the Pi's authoritative directory; run Android/Gradle builds on macOS via `make` (local staging/caching).
- **Docs-first efficiency:** Do not read full `SPEC.md`, `DESIGN.md`, `TASKS.md`, or `BUGS.md` upfront. Search only relevant sections on demand, update `SPEC.md`/`DESIGN.md` before changing behavior or APIs, and open `TASKS.md`/`BUGS.md` only when updating tracking.
- **Dependencies, CI & Automated Releases (Renovate + GitHub Actions + Pi Auto-Sync):**
  - **Renovate:** `renovate.json` extends `github>efarrer/renovate-config` (weekly grouped minor/patch PRs, 7-day `minimumReleaseAge` cooldown, isolated `android-gradle-plugin`/`gradle-wrapper`/major updates).
  - **CI & Quota Optimization:** Thin callers in `.github/workflows/` reference reusable `efarrer/renovate-config/.github/workflows/{go-ci,android-ci-release}.yml@main`. Mixed Go+Android repos split `ci-go.yml` and `ci-android.yml` with `paths:` filters; Android modules use Kotlin `compilerOptions { jvmTarget.set(...) }` DSL.
  - **GitHub APK Releases & Pi Sync:** Playstore app repos build, sign (`PLAYSTORE_KEYSTORE_*`), verify (`aapt2` + `apksigner`), and upload APKs + `playstore-release.json` to the rolling `latest-apk` GitHub Release on `main`/`master`. On the Pi, `pi-auto-sync.timer` (`/home/pi/.local/bin/pi-auto-sync.py`) deploys clean updated Go services (`make check && make deploy`) and pulls newer `latest-apk` releases into Personal Playstore.
  - **Bootstrapping a new project:** Copy `renovate.json` verbatim, add `.github/workflows/ci-go.yml` / `ci-android.yml` (or `ci.yml`) callers + standard `Makefile` targets (`check`, `deploy`, `publish`), and run `bootstrap-repo.sh` from `efarrer/renovate-config` to configure secrets and register with `/home/pi/.config/pi-autodeploy/config.json`.
