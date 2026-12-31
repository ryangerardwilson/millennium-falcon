## ADDED Requirements

### Requirement: R-3X frame stream latency budget
The `musica serve` frame stream MUST maintain a 20 FPS cadence (`<= 50 ms` frame marshaling and publish interval per frame) without stalling playback on slow watchers.

#### Scenario: Publishing a visualizer frame to connected watchers
- **WHEN** `musica serve` marshals and publishes a JSON audio frame to connected `watch` clients on `control.sock`
- **THEN** frame serialization and non-blocking publish complete well within the `50 ms` per-frame budget, and a slow watcher whose queue overflows is dropped without blocking the player loop.
