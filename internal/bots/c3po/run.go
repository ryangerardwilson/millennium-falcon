package c3po

import (
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/clihelp"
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

func helpDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf c3po",
		Version: version.Version,
		Summary: "ryangerardwilson.com website droid (copy management & site admin).",
		Usage:   []string{"mf c3po [help|version]"},
		Sections: []clihelp.Section{
			{
				Title: "Commands",
				Rows: []clihelp.Row{
					{Command: "(no args)", Summary: "Open the website copy management TUI"},
					{Command: "version", Summary: "Print the installed version"},
					{Command: "help", Summary: "Show this help"},
				},
			},
			{
				Title: "Keys",
				Rows: []clihelp.Row{
					{Command: "j / k", Summary: "Move cursor down / up"},
					{Command: "Enter / l", Summary: "Open or edit selected essay or page in vim (:Wrap)"},
					{Command: "n / x", Summary: "Create new item / delete selected item"},
					{Command: "u / d / s", Summary: "Reorder future essay queue / edit weekly slot"},
					{Command: "p / c", Summary: "Set landing page portrait / cover from file path"},
					{Command: "v / h / q", Summary: "Open site in browser / go back / quit"},
				},
			},
		},
		Hints: []string{
			"Config: `~/.mf/config/bots/c3po/config.yaml` (admin key via `nebula crypt`, vault Root / RGW_API_KEY).",
			"Env overrides: `C3PO_WEB_TOKEN`, `C3PO_WEB_ORIGIN`.",
		},
	}
}

// Help is the plain-text help for mf c3po.
var Help = helpDoc().Plain()

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		helpDoc().Render(stdout)
		return 0
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version" || args[0] == "-v") {
		_, _ = fmt.Fprintf(stdout, "mf c3po %s\n", version.Version)
		return 0
	}
	if len(args) > 0 {
		helpDoc().Render(stderr)
		return 2
	}
	if !isTerminal(stdout) {
		helpDoc().Render(stdout)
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
