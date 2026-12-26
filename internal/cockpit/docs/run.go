// Minor bump to 1.1.0: r2d2 docs is a new screen an existing caller can ignore.

// Package docs is r2d2 docs, a navigator over Ryan's documents. The tree is
// the nebula s3 bucket docs, called in process: each object is a document,
// a .md or a .xlsx file, and a directory is the next segment of a key.
// Nothing is kept under ~/Documents; nebula's backup of the store is the
// backup.
package docs

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	c3poscreen "github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/screen"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/quitcode"
	"golang.org/x/term"
)

// Help is the help for r2d2 docs.
const Help = `mf cockpit docs
Ryan's documents, kept in the nebula s3 bucket docs

  mf cockpit docs
    open the navigator
  mf cockpit docs help
    show this help

A document is a .md or a .xlsx file; the suffix match ignores case. The
object in the bucket is the document, and nothing is kept under
~/Documents. A directory is the next segment of a key, and an empty one is
kept by a .dir marker that is never listed.

  j / k        move, and wrap
  l / right    enter the directory, or open the document
  h / left     parent directory; at the root h stays
  a            new document; the name ends in .md or .xlsx
  d            new directory, one name with no slash
  dd           delete the document, or an empty directory
  r            rename the document or the directory
  m            move the document into a directory; empty is the root
  s            sync unsaved local edits to nebula
  ?            show or hide the shortcuts
  q            quit cockpit

Opening a document copies it into a temp file under the system temp dir.
A .md opens in $VISUAL, then $EDITOR, then vim; a .xlsx opens in mf cockpit xl.
Each write (:w) uploads changes to nebula while the editor stays open,
and any final changes upload when the editor exits 0. If saving fails
(for example when offline), the edited copy is kept under
~/.local/share/r2d2/docs/pending (or $XDG_DATA_HOME) and retried when
online, on open, or with s. A non-zero exit skips the final upload.
`

// Run serves r2d2 docs. args are the arguments after the screen name.
func Run(args []string, stdout, stderr io.Writer) int {
	return run(args, stdout, stderr, isTerminal(os.Stdin) && isTerminal(stdout))
}

func run(args []string, stdout, stderr io.Writer, tty bool) int {
	_, rest, err := c3poscreen.TakeResume(args)
	if err != nil {
		fmt.Fprint(stderr, Help)
		return 2
	}
	if len(rest) == 1 && isHelp(rest[0]) {
		fmt.Fprint(stdout, Help)
		return 0
	}
	if len(rest) != 0 {
		fmt.Fprintf(stderr, "docs: unknown argument %q\n", rest[0])
		fmt.Fprint(stderr, Help)
		return 2
	}
	if !tty {
		fmt.Fprint(stdout, Help)
		return 0
	}
	code, err := show()
	if err != nil {
		fmt.Fprintf(stderr, "docs: %s\n", err.Error())
		return 1
	}
	return quitcode.Process(code)
}

// show runs the navigator until the operator leaves. The terminal is
// restored before an error is printed.
func show() (int, error) {
	term, err := openTerminal()
	if err != nil {
		return 0, err
	}
	defer term.close()
	m := newModel()
	m.run = func(cmd *exec.Cmd) error {
		return term.away(func() error {
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			return cmd.Run()
		})
	}
	if err := m.loop(term); err != nil {
		return 0, err
	}
	return m.exit, nil
}

// editor is $VISUAL, then $EDITOR, then vim, as r2d2 o opens text
// (Editor in c3po/o/internal/open, which r2d2 cannot import).
func editor() string {
	if value := os.Getenv("VISUAL"); value != "" {
		return value
	}
	if value := os.Getenv("EDITOR"); value != "" {
		return value
	}
	return "vim"
}

func editorCommand(path string) *exec.Cmd {
	return exec.Command(editor(), path)
}

// workbookCommand runs r2d2 xl on the workbook, as r2d2 o does
// (WorkbookCommand in c3po/o/internal/open).
func workbookCommand(path string) *exec.Cmd {
	if exe, err := os.Executable(); err == nil && filepath.Base(exe) == "mf" {
		return exec.Command(exe, "cockpit", "xl", path)
	}
	if found, err := exec.LookPath("mf"); err == nil && found != "" {
		return exec.Command(found, "cockpit", "xl", path)
	}
	return exec.Command("mf", "cockpit", "xl", path)
}

func isTerminal(w any) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

func isHelp(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "--help"
}
