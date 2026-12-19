## Why

`install.sh from <directory>` builds onto the live `~/.tesseract/bin/tesseract`. A running tesseract then fails the install with `text file busy`, so a pushed commit cannot replace the binary that is already executing. c3po's installer already builds to a temp file and renames it into place.

## What Changes

- `install.sh from <directory>` SHALL build the binary to a temp file in `~/.tesseract/bin` and rename that file onto `tesseract`.
- `install.sh from <file>` SHALL copy the binary to a temp file in that directory and rename it onto `tesseract`.
- A failed build or copy SHALL leave the installed binary as it was.
- Version: patch. The install command and the installed files stay the same; a running binary can now be replaced.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tesseract`: a source or local-binary install replaces `~/.tesseract/bin/tesseract` by rename.

## Impact

- Code: `install.sh`.
- Tests: `install_test.go`.
- A running tesseract keeps the old inode until it exits. The next start uses the new binary.
