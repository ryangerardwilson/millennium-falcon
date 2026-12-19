package peer

import (
	"fmt"
	"strings"

	"github.com/ryangerardwilson/tesseract/internal/tmux"
)

// The root session is permanent once the operator makes it: tesseract
// recreates it on restore, attach, and when any session closes, and
// refuses to rename or kill it. Root panes keep red borders and the same
// pane background as work panes.

// EnsureRoot makes the root session when it is missing and marks it
// managed, kind root, with its look and the hook that keeps it. It clears
// a leftover root pane background.
func EnsureRoot(api *tmux.API) error {
	if !api.HasSession(RootSessionName) {
		if _, err := api.Command("new-session", "-d", "-s", RootSessionName, "-c", api.DefaultStartDirectory()); err != nil {
			return err
		}
	}
	if _, err := Manage(api, RootSessionName, "root"); err != nil {
		return err
	}
	target := sessionTarget(RootSessionName)
	if _, err := api.Command("set-option", "-w", "-u", "-t", target, "window-style"); err != nil {
		return err
	}
	for _, option := range [][2]string{{"pane-border-style", "fg=red"},
		{"pane-active-border-style", "fg=brightred"}} {
		if _, err := api.Command("set-option", "-w", "-t", target, option[0], option[1]); err != nil {
			return err
		}
	}
	panes, err := row(api, RootSessionName)
	if err != nil {
		return err
	}
	for _, p := range panes {
		_, _ = api.Command("set-option", "-p", "-u", "-t", p.ID, "window-style")
		_, _ = api.Command("set-option", "-p", "-u", "-t", p.ID, "@root_mode")
		_, _ = api.Command("set-option", "-p", "-u", "-t", p.ID, "@peer_request")
	}
	keep := fmt.Sprintf("run-shell -b \"%s enforce root >/dev/null 2>&1\"", selfBinary(api))
	_, err = api.Command("set-hook", "-g", "session-closed", keep)
	return err
}

func paneOptionValue(api *tmux.API, paneID, name string) string {
	out, err := api.Command("show-options", "-p", "-qv", "-t", paneID, name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// enforceRoot remakes the root session when its record exists and it is
// gone, and puts a renamed root back under its name.
func enforceRoot(api *tmux.API) error {
	m, ok, err := lookup(RootSessionName)
	if err != nil || !ok {
		return err
	}
	sessions, err := api.ListSessions(true)
	if err != nil {
		return err
	}
	for _, s := range sessions {
		if s.Name != RootSessionName && sessionOption(api, s.Name, managedIDOption) == m.ID {
			if _, err := api.Command("rename-session", "-t", tmux.SessionTarget(s.Name), RootSessionName); err != nil {
				return err
			}
		}
	}
	return EnsureRoot(api)
}
