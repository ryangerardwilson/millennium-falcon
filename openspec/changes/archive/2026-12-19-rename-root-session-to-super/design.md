# Design

`super` replaces `root` as the session name, the managed kind, and the reserved name. `ensure super` creates it. If a live session named `root` is the recorded permanent operator session and `super` is not already live, tesseract renames that session to `super` and rewrites its record.

The `managed_session` check becomes `work` or `super`. An existing table is rebuilt, because the check cannot be altered, and a `root` row becomes `super`.

The tmux root key table keeps its name. It is tmux's key table, not this session.
