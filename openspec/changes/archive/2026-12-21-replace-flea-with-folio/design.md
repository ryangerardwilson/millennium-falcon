# Design

## Launch

`files` matches a Folio window by class `folio` or a `/usr/bin/folio` command line. If none is open, it starts `/usr/bin/folio` through `uwsm-app`. `flea` is no longer accepted.

## Tile

The Apps tile is named `Files` and runs `launch-or-focus.sh files`.

## Rollback

Restore the Flea match and launch lines, and restore the `flea` tile.
