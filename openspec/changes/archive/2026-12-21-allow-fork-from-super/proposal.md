# Change: Allow fork from the super session

`tesseract fork super 1 agy` is refused with "super is not a fork target". The permanent super session is a real managed session, and a named-agent fork should open the new pane there.

## Outcome

`super` is a valid fork source for both `tesseract fork <session> <position>` and `tesseract fork <session> <position> <agent>`.

## Non-goals

No change to how the new pane is added, how handoff works, or the two-argument same-agent path except that `super` is no longer refused before the peer is resolved.
