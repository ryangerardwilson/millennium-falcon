package menu

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/quitcode"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/screen"
	"golang.org/x/term"
)

type model struct {
	cursor int
	status string
	help   bool
	width  int
	height int
	facts  facts
}

type cameBack struct{ err error }

// Run opens the screen menu when stdout is a terminal.
// The second result is false when there is no terminal, and nothing is printed.
func Run(stdout, stderr io.Writer) (int, bool) {
	if !isTerminal(stdout) {
		return 0, false
	}
	program := tea.NewProgram(model{}, tea.WithAltScreen(), tea.WithInput(os.Stdin), tea.WithOutput(stdout))
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(stderr, "cockpit: %s\n", err.Error())
		return 1, true
	}
	return 0, true
}

// Init reads the versions and hardware in the background.
func (m model) Init() tea.Cmd { return readFacts }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.key(msg)
	case factsMsg:
		m.facts = facts(msg)
		return m, nil
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case cameBack:
		if quitcode.AppExit(msg.err) {
			return m, tea.Quit
		}
		m.status = exitStatus(msg.err)
		return m, nil
	default:
		return m, nil
	}
}

// key handles a key.
func (m model) key(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "?":
		m.help = !m.help
		return m, nil
	case "esc":
		if m.help {
			m.help = false
			return m, nil
		}
		return m, tea.Quit
	case "q", "ctrl+c":
		return m, tea.Quit
	case "j", "down":
		if m.help {
			return m, nil
		}
		m.cursor = cycled(m.cursor, 1, len(screen.Screens))
		return m, nil
	case "k", "up":
		if m.help {
			return m, nil
		}
		m.cursor = cycled(m.cursor, -1, len(screen.Screens))
		return m, nil
	case "enter", "l":
		if m.help {
			return m, nil
		}
		cmd := exec.Command(executable(), "cockpit", screen.Screens[m.cursor].Name)
		cmd.Env = append(os.Environ(), quitcode.FromMenu+"=1")
		return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
			return cameBack{err}
		})
	default:
		return m, nil
	}
}

func cycled(cursor, delta, n int) int {
	if n <= 0 {
		return 0
	}
	if cursor < 0 {
		cursor = 0
	} else if cursor >= n {
		cursor = n - 1
	}
	return (cursor + delta%n + n) % n
}

func (m model) View() string {
	if m.help {
		return "mf cockpit\n\nj/k    move\nenter  open\nl      open\n?      shortcuts\nq      quit\n"
	}
	rest := append(versionLines(m.facts, m.width), "")
	rest = append(rest, m.screenRows()...)
	if m.status != "" {
		rest = append(rest, "", m.status)
	}
	return strings.Join(rest, "\n") + "\n"
}

// screenRows are plain text, with no escape sequences, so the cursor mark is the only thing that changes.
func (m model) screenRows() []string {
	rows := make([]string, len(screen.Screens))
	for i, s := range screen.Screens {
		mark := "  "
		if i == m.cursor {
			mark = "> "
		}
		rows[i] = mark + s.Line()
	}
	return rows
}

func exitStatus(err error) string {
	if err == nil {
		return ""
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return fmt.Sprintf("screen exited %d", exit.ExitCode())
	}
	return err.Error()
}

func executable() string {
	path, err := os.Executable()
	if err != nil || path == "" {
		return os.Args[0]
	}
	return path
}

func isTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}
