# Operations

Configuration backup/restore, SQLite durability, systemd services, and recovery procedures for `millennium-falcon`.

## Configuration Migration & Nebula Backup

Migrate legacy configs into `~/.mf/config/` and local tokens into `~/.mf/secrets/`:

```sh
mf config migrate
mf config validate
mf config backup
```

Restore `~/.mf/config/` onto a fresh workstation:

```sh
mf config restore
```

`mf config backup` runs `ScanDirForSecrets` and refuses to upload if any credential, private key, or token pattern appears under `~/.mf/config/`.

## SQLite Durability

Application SQLite databases are replicated to `s3://backups/` by `nebula keep`:

```sh
nebula keep status
nebula keep flush
```

Before rebooting or shutting down, `mf reboot` and `mf shutdown` snapshot tmux sessions and wait until `nebula keep` flushes all tracked databases.

## Systemd User Units & Live Daemon Reload

`install.sh` manages:

- `mf-restore.service`, `mf-snapshot.timer`, `mf-sleep-snapshot.service`
- `mf-display.service`
- `mf-looptab.service`
- `mf-clean.timer`
- `mf-slack.timer`
- `mf-gmail.timer` (`mf r2d2 gmail timer install|disable|status`)
- `mf-c3po-releases.timer` (`mf c3po release timer install|disable|status`)

Reload the running R-3X music daemon after installing a new `mf` binary:

```sh
mf r3x reload
```

## Rollback

Roll back `bots/c3po/site` (`ryangerardwilson.com`) on the Nebula host:

```sh
nebula run rollback rgw
```
