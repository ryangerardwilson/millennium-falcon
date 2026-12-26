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
	"github.com/ryangerardwilson/millennium-falcon/internal/core/clihelp"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

var screenArgHints = map[string]string{
	"crusade":   "[args...]",
	"km":        "[status|help]",
	"cyclotree": "[symbol] [dir]",
	"l":         "[path] [flags]",
	"o":         "[args...]",
	"xl":        "[file]",
	"looptab":   "[cmd]",
	"rec":       "[cmd]",
	"skills":    "[cmd]",
}

func helpDoc() clihelp.Doc {
	rows := make([]clihelp.Row, 0, len(screen.Screens))
	for _, sc := range screen.Screens {
		cmd := sc.Name
		if hint, ok := screenArgHints[sc.Name]; ok {
			cmd += " " + hint
		}
		rows = append(rows, clihelp.Row{Command: cmd, Summary: sentenceCase(sc.Blurb)})
	}
	return clihelp.Doc{
		Name:    "mf cockpit",
		Version: version.Version,
		Summary: "Millennium Falcon operator terminal.",
		Usage:   []string{"mf cockpit [screen] [args...]", "mf cp [screen] [args...]"},
		Sections: []clihelp.Section{
			{Title: "Screens", Rows: rows},
			{
				Title: "Actions",
				Rows: []clihelp.Row{
					{Command: "(no args)", Summary: "Open the interactive Cockpit menu on a TTY"},
					{Command: "version", Summary: "Print the installed version"},
					{Command: "help", Summary: "Show this help"},
				},
			},
		},
		Hints: []string{
			"Navigation: `j`/`k` move, `Enter`/`l` open, `h` back, `q` quit.",
			"Bots run directly via `mf r2d2`, `mf k2so`, `mf c3po` (website), `mf r3x` (music), and `mf l337` (memory).",
		},
	}
}

// Help is the plain-text Cockpit help.
var Help = helpDoc().Plain()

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
		helpDoc().Render(stdout)
		return 0
	}
	if helpWord(rest[0]) {
		helpDoc().Render(stdout)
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
		_, _ = fmt.Fprintf(stderr, "unknown screen %q\n\n", name)
		helpDoc().Render(stderr)
		return 2
	}
	return screen.Launch(name, rest[1:], stdout, stderr)
}

func helpWord(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "--help"
}

func versionWord(arg string) bool {
	return arg == "version" || arg == "-v" || arg == "--version"
}

func sentenceCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
