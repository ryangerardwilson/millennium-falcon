package peer

import (
	"fmt"
	"io"
	"strconv"

	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

// Usage is the valid shapes of the peer commands.
const Usage = "tesseract fork <session> <position> [<agent>] | tesseract manage session <name> | tesseract start session <dir> [--attach] [--env NAME=VALUE]... -- <command...> | tesseract resolve session <pane-id> | tesseract stamp pane <pane-id> | tesseract add pane <session> [<dir>] | tesseract enforce row <session> | tesseract list managed | tesseract resolve peer <session> <position> | tesseract resolve pane <pane-id> | tesseract locate peer <peer-id> | tesseract list peers [--json] | tesseract ensure super | tesseract enforce super | tesseract restart sessions"

// IsCommand reports whether argv is a peer command.
func IsCommand(argv []string) bool {
	if len(argv) < 2 {
		return false
	}
	switch argv[0] + " " + argv[1] {
	case "manage session", "start session", "resolve session", "stamp pane", "add pane", "enforce row", "list managed", "resolve peer", "resolve pane", "locate peer",
		"list peers",
		"ensure super", "enforce super", "restart sessions":
		return true
	}
	return false
}

// Run runs one peer command.
func Run(argv []string, api *tmux.API, out, errOut io.Writer) int {
	if err := run(argv, api, out); err != nil {
		fmt.Fprintln(errOut, "tesseract:", err)
		return 1
	}
	return 0
}

func run(argv []string, api *tmux.API, out io.Writer) error {
	if len(argv) < 2 {
		return fmt.Errorf("valid shape: %s", Usage)
	}
	words := argv[0] + " " + argv[1]
	args := argv[2:]
	switch {
	case words == "manage session" && len(args) == 1:
		m, err := Manage(api, args[0], "work")
		if err == nil {
			fmt.Fprintf(out, "%s\t%s\t%s\n", m.Name, m.Kind, m.ID)
		}
		return err
	case words == "start session":
		return startSession(api, args, out)
	case words == "resolve session" && len(args) == 1:
		p, err := PaneSession(api, args[0])
		if err == nil {
			fmt.Fprintf(out, "%s\t%s\t%d\n", p.Session, or(p.Kind, "-"), p.PID)
		}
		return err
	case words == "stamp pane" && len(args) == 1:
		id, err := StampPane(api, args[0])
		if err == nil {
			fmt.Fprintln(out, id)
		}
		return err
	case words == "add pane" && (len(args) == 1 || len(args) == 2):
		dir := ""
		if len(args) == 2 {
			dir = args[1]
		}
		id, err := AddPane(api, args[0], dir)
		if err == nil {
			fmt.Fprintln(out, id)
		}
		return err
	case words == "enforce row" && len(args) == 1:
		return EnforceRow(api, args[0])
	case words == "resolve peer" && len(args) == 2:
		position, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("position %q is not a number", args[1])
		}
		id, err := Resolve(api, args[0], position)
		if err == nil {
			fmt.Fprintln(out, id)
		}
		return err
	case words == "resolve pane" && len(args) == 1:
		id, err := PaneOwner(api, args[0])
		if err == nil {
			fmt.Fprintln(out, id)
		}
		return err
	case words == "locate peer" && len(args) == 1:
		l, err := locate(api, args[0])
		if err == nil {
			fmt.Fprintf(out, "%s %d\n", l.Session, l.Position)
		}
		return err
	case words == "list peers" && (len(args) == 0 || len(args) == 1 && args[0] == "--json"):
		return listPeers(api, len(args) == 1, out)
	case words == "ensure super" && len(args) == 0:
		return EnsureSuper(api)
	case words == "enforce super" && len(args) == 0:
		return enforceSuper(api)
	case words == "list managed" && len(args) == 0:
		all, err := list()
		for _, m := range all {
			fmt.Fprintf(out, "%s\t%s\t%s\n", m.Name, m.Kind, m.ID)
		}
		return err
	case words == "restart sessions" && len(args) == 0:
		left, err := RestartSessions(api, out)
		if err != nil {
			return err
		}
		if left > 0 {
			return fmt.Errorf("%d agent panes left running", left)
		}
		return nil
	}
	return fmt.Errorf("valid shape: %s", Usage)
}

// startSession is tesseract start session: it prints the new session's
// name and pane, or with --attach becomes the tmux client attached to it.
func startSession(api *tmux.API, args []string, out io.Writer) error {
	dir, attachTo, env, argv, err := parseStart(args)
	if err != nil {
		return err
	}
	s, err := StartSession(api, dir, env, argv)
	if err != nil {
		return err
	}
	if attachTo {
		return attach(api, s.Name)
	}
	fmt.Fprintf(out, "%s\t%s\n", s.Name, s.Pane)
	return nil
}

func or(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}
