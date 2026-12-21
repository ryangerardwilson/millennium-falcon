# Change: Fork a named agent in this pane

`tesseract fork super 1 agy` adds a pane and prints its id. The operator ran it in a shell pane and the agent opened beside that pane.

## Why

A named-agent fork is the same command as a same-agent fork. Both should take the pane where the command runs. The source peer stays in its own pane.

## What Changes

- `tesseract fork <session> <position> <agent>` execs `k2so fork <session> <position> <agent>` in this process after `k2so fork --check`. It does not add a pane and does not print a pane id.
- The prefix menu still opens a pane beside the active peer and runs that same command there, so the peer under the menu keeps running.

## Outcome

Typing `tesseract fork super 1 agy` in a shell pane replaces that shell with the forked agent.

## Non-goals

No change to k2so's conversation lookup, to the two-argument fork, or to `tesseract continue` (still not a command).
