// Package km is Cockpit's interactive configuration screen for keyd sticky keys.
// km is a ship subsystem (not a droid) stored under km: in ~/.mf/config/ship.yaml
// and applied through internal/keyd.
package km

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/quitcode"
	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
	"github.com/ryangerardwilson/millennium-falcon/internal/keyd"
	"golang.org/x/term"
)

const Help = `mf cockpit km
configure keyd sticky-keys in ~/.mf/config/ship.yaml and inspect/apply via keyd

  mf cockpit km
    open the interactive km configuration screen
  mf cockpit km status
    print current km config and keyd status
  mf cockpit km help
    show this help

Keys: t toggle enabled, e edit ship.yaml in $EDITOR/vim, a apply keyd config, h back, q quit.
`

type model struct {
	layout paths.Layout
	cfg    coreconfig.ShipConfig
	status string
	exit   int
}

type editorDoneMsg struct{ err error }

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		_, _ = fmt.Fprint(stdout, Help)
		return 0
	}
	layout := paths.Resolve("")
	cfg, err := coreconfig.LoadShip(layout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf cockpit km: %v\n", err)
		return 1
	}
	if len(args) == 1 && args[0] == "status" {
		_, _ = fmt.Fprintf(stdout, "config:  %s\nenabled: %v\n", layout.ShipConfig(), cfg.KM.Enabled)
		if cfg.KM.StickyKeysConfig != "" {
			_, _ = fmt.Fprintf(stdout, "custom:  %d bytes\n", len(cfg.KM.StickyKeysConfig))
		}
		return keyd.NewRunner(stdout, stderr, nil).Run([]string{"status"})
	}
	if len(args) > 0 {
		_, _ = fmt.Fprint(stderr, Help)
		return 2
	}
	if !isTerminal(stdout) {
		_, _ = fmt.Fprint(stdout, Help)
		return 0
	}
	m := model{layout: layout, cfg: cfg, status: "ready"}
	prog := tea.NewProgram(m, tea.WithAltScreen(), tea.WithInput(os.Stdin), tea.WithOutput(stdout))
	final, err := prog.Run()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf cockpit km: %v\n", err)
		return 1
	}
	if end, ok := final.(model); ok {
		return quitcode.Process(end.exit)
	}
	return 0
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case editorDoneMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("editor error: %v", msg.err)
			return m, nil
		}
		next, err := coreconfig.LoadShip(m.layout)
		if err != nil {
			m.status = fmt.Sprintf("invalid ship.yaml: %v", err)
			return m, nil
		}
		m.cfg = next
		m.status = "reloaded ship.yaml"
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg.String())
	default:
		return m, nil
	}
}

func (m model) handleKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "h", "esc":
		m.exit = 0
		return m, tea.Quit
	case "q", "ctrl+c":
		m.exit = quitcode.App
		return m, tea.Quit
	case "t":
		m.cfg.KM.Enabled = !m.cfg.KM.Enabled
		if err := coreconfig.SaveYAMLFile(m.layout.ShipConfig(), m.cfg); err != nil {
			m.status = fmt.Sprintf("save failed: %v", err)
			return m, nil
		}
		m.status = fmt.Sprintf("km enabled = %v", m.cfg.KM.Enabled)
		return m, nil
	case "e":
		if _, err := os.Stat(m.layout.ShipConfig()); os.IsNotExist(err) {
			_ = coreconfig.SaveYAMLFile(m.layout.ShipConfig(), m.cfg)
		}
		editor := strings.TrimSpace(os.Getenv("VISUAL"))
		if editor == "" {
			editor = strings.TrimSpace(os.Getenv("EDITOR"))
		}
		if editor == "" {
			editor = "vim"
		}
		cmd := exec.Command(editor, m.layout.ShipConfig())
		return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
			return editorDoneMsg{err: err}
		})
	default:
		return m, nil
	}
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString("COCKPIT  KM (KEYD STICKY KEYS)\n\n")
	fmt.Fprintf(&b, "  config   %s\n", m.layout.ShipConfig())
	fmt.Fprintf(&b, "  enabled  %v\n", m.cfg.KM.Enabled)
	if m.cfg.KM.StickyKeysConfig != "" {
		fmt.Fprintf(&b, "  override %d bytes\n", len(m.cfg.KM.StickyKeysConfig))
	} else {
		b.WriteString("  override (using shipped keyd/keyd.config)\n")
	}
	fmt.Fprintf(&b, "\n  status: %s\n", m.status)
	b.WriteString("\n  t toggle   e edit ship.yaml   h back   q quit\n")
	return b.String()
}

func isTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}
