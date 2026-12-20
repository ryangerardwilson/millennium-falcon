## Context

`SpaceStage` draws a full-screen void at `voidOpacity` 0.97. The interactive overlay wants that dark field. Follow mode is a hold overlay over the current workspace, and the panel is already transparent, but the stage still paints the void.

## Decision

The follow host sets `voidOpacity` to 0. The interactive overlay leaves the default. The planets, rings, and headline stay.

## Failure

If follow mode still painted the void, the workspace would stay hidden. The asset test requires the follow host to clear the void.

## Rollback

Restore the follow host's default void. The interactive overlay is unchanged either way.
