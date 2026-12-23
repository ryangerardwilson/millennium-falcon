package c3po

import (
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
	"github.com/ryangerardwilson/nebula/crypt"
	"golang.org/x/term"
)

const quitCodeApp = 86

func processQuitCode(code int) int {
	if code == quitCodeApp {
		return 0
	}
	return code
}

// Help is the help for mf c3po.
const Help = `mf c3po
the ryangerardwilson.com website droid (copy management & site admin)

  mf c3po
    open the website copy management panel
  mf c3po help
    show this help
  mf c3po version
    print the version

Configuration lives in ~/.mf/config/bots/c3po/config.yaml.
The admin API key is read with nebula crypt (default vault Root, item RGW_API_KEY)
after the screen opens. C3PO_WEB_TOKEN / R2D2_WEB_TOKEN and
C3PO_WEB_ORIGIN / R2D2_WEB_ORIGIN override the config.

Essays and pages open in vim with :Wrap. A blank line keeps paragraphs apart.
The title is the first paragraph.

j and k move. Enter and l open or edit. n creates. x deletes. On essays, u and d
move a future essay in the queue, and s edits the weekly slot. On the landing page,
p and c set the portrait and the cover from a file path. v opens the site.
h goes back. q quits.
`

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		_, _ = fmt.Fprint(stdout, Help)
		return 0
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version" || args[0] == "-v") {
		_, _ = fmt.Fprintf(stdout, "mf c3po %s\n", version.Version)
		return 0
	}
	if len(args) > 0 {
		_, _ = fmt.Fprint(stderr, Help)
		return 2
	}
	if !isTerminal(stdout) {
		_, _ = fmt.Fprint(stdout, Help)
		return 0
	}
	cfg, err := coreconfig.LoadC3PO(paths.Resolve(""))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf c3po: %v\n", err)
		return 1
	}
	origin := firstNonEmpty(os.Getenv("C3PO_WEB_ORIGIN"), os.Getenv("R2D2_WEB_ORIGIN"), cfg.Origin, "https://ryangerardwilson.com")
	token := firstNonEmpty(os.Getenv("C3PO_WEB_TOKEN"), os.Getenv("R2D2_WEB_TOKEN"))
	vault := firstNonEmpty(cfg.TokenVault, "Root")
	item := firstNonEmpty(cfg.TokenItem, "RGW_API_KEY")

	m := newModel(origin, token, func() (string, error) {
		return crypt.Get(vault, item)
	})
	program := tea.NewProgram(m, tea.WithAltScreen(), tea.WithInput(os.Stdin), tea.WithOutput(stdout))
	final, err := program.Run()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf c3po: %s\n", err.Error())
		return 1
	}
	if end, ok := final.(model); ok {
		return processQuitCode(end.exit)
	}
	return 0
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func isTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}
