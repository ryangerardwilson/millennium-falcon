# Tasks

- [ ] 1. Draft and validate OpenSpec change `bootstrap-credentials-from-crypt`.
- [ ] 2. Implement `internal/bootstrap/secrets.go` (`CryptClient`, SSH/proxy/config materialization, `gh` auth, `MF_SECRETS_BUNDLE` restore + `--push-secrets`) and unit tests.
- [ ] 3. Update `README.md`, `docs/local-development.md`, bump version to `9.3.0`, archive OpenSpec, run tests, commit, push, and install `mf`.
- [ ] 4. Seed `NEBULA_SSH_PROXY_TOKEN` and `MF_SECRETS_BUNDLE` into `nebula crypt Root`, and update/sync private `root` skill.
- [ ] 5. Verify `mf bootstrap` idempotence and fresh-home simulation.
