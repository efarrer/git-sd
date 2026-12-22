# AGENTS.md — git-sd

Stacked diff CLI for GitHub (`git-sd`).

- **Pi Path:** `/media/thumbdrive/git-sd.source`
- **Docs:** `SPEC.md` (CLI contract), `DESIGN.md` (architecture), `DEVELOPMENT.md` (integration/sim strategy), `TASKS.md`, `BUGS.md`, [Validation Skill](./skills/validation/SKILL.md).
- Search relevant sections of `SPEC.md`/`DESIGN.md` on demand before editing; update `SPEC.md`/`DESIGN.md` first for contract/design changes, and keep `sd-sim.sh` in sync when UX changes.
- **Commands:** `make vet`, `make build`, `make test` (long integration suite; use `PKG=`/`RUN=` for targeted tests).
- **Autonomous Validation:** When instructed to "Validate Implementation," follow the Validation Loop in `skills/validation/SKILL.md` and track findings in `BUGS.md`.
- **Dependencies & CI:** Managed by Renovate (`renovate.json` extending `github>efarrer/renovate-config`) with GitHub Actions CI (`.github/workflows/ci.yml`) running unit tests on PRs.
