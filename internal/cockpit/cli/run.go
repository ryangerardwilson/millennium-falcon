package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/books"
	crusadecli "github.com/ryangerardwilson/millennium-falcon/internal/cockpit/crusade"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/docs"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/health"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/km"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/l337screen"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/menu"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/rec"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/screen"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/skills"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

// Help is the Cockpit help.
var Help = helpUsage + "screens:\n" + screenLines() + "\n" + helpTail

const helpUsage = `mf cockpit is the Millennium Falcon operator terminal.
Bots are invoked directly via mf r2d2, mf k2so, mf c3po (website), mf r3x (music), and mf l337 (memory).

  mf cockpit
    open the Cockpit screen menu
  mf cockpit crusade [args...]
    outcomes, daily checklist, calendar, boxes, and NLP (defaults to open)
  mf cockpit km [status|help]
    configure keyd sticky keys in ~/.mf/config/ship.yaml
  mf cockpit cyclotree [symbol] [dir]
  mf cockpit l [path] [flags]
  mf cockpit o [args...]
  mf cockpit docs
  mf cockpit books
  mf cockpit tunnel
  mf cockpit pass
  mf cockpit deport
  mf cockpit xl [file]
  mf cockpit looptab [run|now|check|status|inspect|stream|kill|service|list|register|remove|show]
  mf cockpit slack
  mf cockpit health
  mf cockpit rec [start|pause|resume|stop|focus|quit|status|toggle]
  mf cockpit skills [save|remove|rename|list|get|promote|sync]
  mf cockpit l337
  mf cockpit version
  mf cockpit help

`

const helpTail = `A pipe prints this text. A terminal opens the menu. j and k move, Enter
and l open the screen, and q quits. Inside a screen, h goes back and l
opens the row. Website copy management lives in mf c3po.
`

func screenLines() string {
	var b strings.Builder
	for _, s := range screen.Screens {
		b.WriteString("  " + s.Line() + "\n")
	}
	return b.String()
}

// Run dispatches one Cockpit screen.
func Run(args []string, stdout, stderr io.Writer) int {
	rest := []string{}
	if len(args) > 0 {
		rest = args[1:]
	}
	if len(rest) == 0 {
		if code, opened := menu.Run(stdout, stderr); opened {
			return code
		}
		_, _ = fmt.Fprint(stdout, Help)
		return 0
	}
	if helpWord(rest[0]) {
		_, _ = fmt.Fprint(stdout, Help)
		return 0
	}
	if versionWord(rest[0]) && len(rest) == 1 {
		_, _ = fmt.Fprintf(stdout, "mf cockpit %s\n", version.Version)
		return 0
	}
	name := rest[0]
	switch name {
	case "crusade":
		sub := rest[1:]
		if len(sub) == 0 {
			sub = []string{"open"}
		}
		return crusadecli.Run(sub, stdout, stderr)
	case "km":
		return km.Run(rest[1:], stdout, stderr)
	case "docs":
		return docs.Run(rest[1:], stdout, stderr)
	case "books":
		return books.Run(rest[1:], stdout, stderr)
	case "looptab":
		return looptab.Run(rest[1:], stdout, stderr)
	case "health":
		return health.Run(rest[1:], stdout, stderr)
	case "r3x", "musica":
		return runMusica(rest[1:], stdout, stderr)
	case "rec":
		return rec.Run(rest[1:], stdout, stderr)
	case "skills":
		return skills.Run(rest[1:], stdout, stderr)
	case "l337":
		return l337screen.Run(rest[1:], stdout, stderr)
	}
	if !screen.Known(name) {
		_, _ = fmt.Fprintf(stderr, "unknown screen %q\n", name)
		_, _ = fmt.Fprint(stderr, Help)
		return 2
	}
	return screen.Launch(name, rest[1:], stdout, stderr)
}

func helpWord(word string) bool {
	return word == "help" || word == "-h" || word == "--help"
}

func versionWord(word string) bool {
	return word == "version" || word == "--version" || word == "-v"
}
