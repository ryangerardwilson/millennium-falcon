package screen

import (
	"fmt"
	"io"

	r2d2screen "github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/screen"
)

// Screen is one screen Cockpit opens and the line the menu and the help show for it.
type Screen struct {
	Name  string
	Blurb string
}

// Screens are the screens Cockpit opens, in menu order. Website copy management
// belongs to mf c3po, not Cockpit.
var Screens = []Screen{
	{"crusade", "outcomes, daily checklist, calendar, boxes, and NLP"},
	{"km", "keyd sticky-keys configuration"},
	{"cyclotree", "calls of one function, as a tree you move with hjkl"},
	{"l", "compact gray tree of a directory"},
	{"o", "vim-inspired file navigator"},
	{"docs", "documents in nebula s3, .md and .xlsx"},
	{"books", "books in nebula s3, .pdf"},
	{"tunnel", "Cloudflare Tunnel route editor"},
	{"pass", "1Password vaults, then copy one item"},
	{"deport", "occupied external ports, freed with dd"},
	{"xl", "spreadsheet for a budget workbook"},
	{"looptab", "Looptab jobs, run one now or edit the jobs file"},
	{"slack", "direct messages, tags, and what to know"},
	{"health", "background jobs and nebula backups"},
	{"rec", "screen recorder and camera"},
	{"skills", "shared skills for Claude Code, Grok Build, and Codex"},
	{"l337", "shared cross-agent memory across Claude, Codex, Grok, and Agy"},
}

// Line is the screen as the menu and the help list it, after a two-column mark.
func (s Screen) Line() string {
	return fmt.Sprintf("%-12s %s", s.Name, s.Blurb)
}

// Known reports whether name is a Cockpit screen.
func Known(name string) bool {
	for _, screen := range Screens {
		if screen.Name == name {
			return true
		}
	}
	return false
}

// Own reports whether Cockpit runs the screen itself rather than through r2d2.
func Own(name string) bool {
	switch name {
	case "crusade", "km", "docs", "books", "looptab", "health", "rec", "skills", "l337":
		return true
	default:
		return false
	}
}

// Launch runs a screen backed by r2d2 in process.
func Launch(name string, args []string, stdout, stderr io.Writer) int {
	if Own(name) || !Known(name) {
		_, _ = fmt.Fprintf(stderr, "unknown screen %q\n", name)
		return 2
	}
	return r2d2screen.Run(name, args, stdout, stderr)
}
