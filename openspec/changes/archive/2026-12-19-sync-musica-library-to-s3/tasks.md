## 1. Sync

- [x] 1.1 Sync the music directory with bucket `music` when the library opens
- [x] 1.2 Put a finished download in that bucket

## 2. Check

- [x] 2.1 Validate with `openspec validate sync-musica-library-to-s3 --strict`
- [x] 2.2 Run `GOWORK=off go test ./internal/musica/cloud ./internal/musica/cli ./internal/musica/download`
