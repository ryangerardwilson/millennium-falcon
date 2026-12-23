# Tasks

- [ ] 1. Create and validate OpenSpec change `cockpit-looptab-skills-and-bootstrap`.
- [ ] 2. Absorb Looptab engine and jobs catalog into `internal/cockpit/looptab/`, remove `internal/bots/r2d2/looptab/`, add `CockpitConfigDir()`, and update config migration.
- [ ] 3. Move `internal/bots/r2d2/skills/` into `internal/cockpit/skills/store/`, wire CLI + TUI in `mf cockpit skills`, and remove `skills` from `mf r2d2`.
- [ ] 4. Implement `internal/bootstrap` (`mf bootstrap`), update `cmd/mf/main.go`, `architecture_test.go`, `install.sh` (`mf-looptab.service`, legacy unit retirement, `mf bootstrap`), desktop bar/status scripts, and Cockpit `health` catalog.
- [ ] 5. Update docs (`README.md`, `docs/architecture.md`, `docs/local-development.md`), bump version, run full tests, archive OpenSpec change, commit, push, and install `mf`.
- [ ] 6. Migrate live looptab config to `~/.mf/config/cockpit/looptab/`, back up via `mf config backup`, update and sync private `root` skill via `mf cockpit skills`, move `~/.local/bin/{genesys,looptab}` to Trash, and archive `ryangerardwilson/genesys`.
- [ ] 7. Verify `mf-looptab.service`, `mf cockpit looptab status`, `mf cockpit skills`, `mf bootstrap`, and `mf config validate`.
