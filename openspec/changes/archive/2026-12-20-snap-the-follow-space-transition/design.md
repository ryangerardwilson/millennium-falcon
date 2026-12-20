## Context

Follow mode reuses `arrive()`: presence 420 ms, camera approach 1150 ms, spin 1500 ms, then shells unfurl after a 420 ms pause. The orbit uses a 400 ms smoothed ease. Follow mode also waits 120 ms between space reads.

## Decision

Follow mode sets shorter opening durations and a smaller spin. The orbit uses a 180 ms OutCubic turn for every host, so a workspace move snaps. Follow mode polls every 40 ms. The interactive overlay keeps the longer opening.

## Failure

If follow mode still used the long opening, the hold would hide before the planets settled. The asset test requires the short follow opening and the 180 ms orbit.

## Rollback

Restore the shared opening and the 400 ms orbit.
