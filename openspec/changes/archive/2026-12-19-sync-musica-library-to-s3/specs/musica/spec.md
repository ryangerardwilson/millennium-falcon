## MODIFIED Requirements

### Requirement: nebula s3 backs up application state

musica MUST keep downloads and the saved music directory in its own sqlite file. While the machine is up and `SQLX_ROOT` is unset, that file MUST be `$XDG_RUNTIME_DIR/musica/musica.sqlite`. nebula `s3` MUST store the backup at `s3://backups/musica.sqlite`. The application MUST NOT call nebula sql. A failed s3 call MUST NOT roll back the local sqlite write. Audio files MUST live in the nebula s3 bucket `music`. The configured music directory MUST be the playback cache: opening the library MUST put a local track the bucket lacks and MUST pull a remote track the directory lacks. A finished download MUST put that track in the bucket. A failed sync MUST NOT stop playback of the local cache.

#### Scenario: Restore a missing database

- **GIVEN** the runtime sqlite file is missing and `s3://backups/musica.sqlite` exists
- **WHEN** musica opens its database
- **THEN** it MUST restore that object before creating a new file

#### Scenario: Publish after a download changes

- **GIVEN** a download is queued, finished, failed, or cancelled
- **WHEN** musica records that state
- **THEN** it MUST put the sqlite file at `s3://backups/musica.sqlite`

#### Scenario: A missing local track is pulled

- **GIVEN** bucket `music` holds `focus/Flow.mp3` and the music directory does not
- **WHEN** the library opens
- **THEN** `focus/Flow.mp3` MUST be in the music directory
