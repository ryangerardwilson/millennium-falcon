// Package clippy copies a multiline text to the Wayland clipboard.
package clippy

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/internal/version"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/brokerwire"
)

// Help is the text for mf r2d2 clippy and mf r2d2 help -f clippy.
const Help = `mf r2d2 clippy
copy a multiline text to the clipboard

  mf r2d2 clippy
    read stdin until EOF and copy it
  mf r2d2 clippy <text...>
    copy those words as one string
  mf r2d2 clippy help
    show this help
  mf r2d2 clippy version
    print the mf r2d2 version

The text is not printed. Success prints copied.
On a terminal with no text, this help is printed instead.
`

// Run serves mf r2d2 clippy. args are the words after clippy.
func Run(args []string, stdout, stderr io.Writer) int {
	return runWithBroker(args, stdout, stderr, os.Stdin, WLCopy{}, brokerwire.Socket())
}

func run(args []string, stdout, stderr io.Writer, stdin io.Reader, board Clipboard) int {
	return runWithBroker(args, stdout, stderr, stdin, board, "")
}

func runWithBroker(args []string, stdout, stderr io.Writer, stdin io.Reader, board Clipboard, broker string) int {
	if len(args) == 1 && helpWord(args[0]) {
		return showHelp(stdout)
	}
	if len(args) == 1 && versionWord(args[0]) {
		fmt.Fprintln(stdout, "mf r2d2 "+version.String())
		return 0
	}
	if len(args) == 0 && terminal(stdin) {
		return showHelp(stdout)
	}
	text, err := payload(args, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "clippy: %s\n", err)
		return 1
	}
	if text == "" {
		fmt.Fprintln(stderr, "usage: mf r2d2 clippy [text...]")
		fmt.Fprint(stderr, Help)
		return 2
	}
	if broker != "" {
		code, err := brokerwire.Call(broker, brokerwire.Request{Op: CopyOp, Stdin: []byte(text)}, stdout, stderr)
		if err != nil {
			fmt.Fprintln(stderr, "c3po:", err)
		}
		return code
	}
	return copyText(text, stdout, stderr, board)
}

func showHelp(stdout io.Writer) int {
	fmt.Fprint(stdout, Help)
	return 0
}

func helpWord(word string) bool {
	return word == "help" || word == "-h" || word == "--help"
}

func versionWord(word string) bool {
	return word == "version" || word == "--version" || word == "-v"
}

func terminal(stdin io.Reader) bool {
	file, ok := stdin.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func payload(args []string, stdin io.Reader) (string, error) {
	if len(args) > 0 {
		return strings.Join(args, " "), nil
	}
	raw, err := io.ReadAll(stdin)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func copyText(text string, stdout, stderr io.Writer, board Clipboard) int {
	if err := board.Copy(text, stderr); err != nil {
		fmt.Fprintln(stderr, err.Error())
		return 1
	}
	fmt.Fprintln(stdout, "copied")
	return 0
}
