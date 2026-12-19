## Why

Music lived on Google Drive. The library now lives in the nebula s3 bucket `music`, and the local music directory is the playback cache.

## What Changes

- Opening the saved library SHALL sync the music directory with bucket `music`.
- A finished download SHALL put the new track in that bucket.
- A failed sync SHALL leave the local cache playable.
- Version: minor. Sync is behavior an existing caller can ignore.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `musica`: audio files are stored in bucket `music`, and the local directory is the playback cache.

## Impact

- Code: `internal/musica/cloud`, library open, download finish.
