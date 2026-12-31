package peer

import (
	"fmt"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

// The super session is permanent once the operator makes it: tesseract
// recreates it on restore, attach, and when any session closes, and
// refuses to rename or kill it. Super panes keep red borders and the same
// pane background as work panes.

// adoptRootSession renames a live root session to super when it is the
// recorded permanent operator session and super is not already live.
func adoptRootSession(api *tmux.API) error {
	if db, _, err := openDB(); err != nil {
		return err
	} else {
		_ = orm.Close(db)
	}
	if api.HasSession(SuperSessionName) || !api.HasSession("root") {
		return nil
	}
	m, ok, err := lookup(SuperSessionName)
	if err != nil || !ok {
		return err
	}
	kind := sessionOption(api, "root", kindOption)
	id := sessionOption(api, "root", managedIDOption)
	if kind == "work" {
		return nil
	}
	if id != "" && id != m.ID && kind != "root" && kind != "super" {
		return nil
	}
	_, err = api.Command("rename-session", "-t", tmux.SessionTarget("root"), SuperSessionName)
	return err
}

// EnsureSuper makes the super session when it is missing and marks it
// managed, kind super, with its look and the hook that keeps it. It clears
// a leftover super pane background. A live root operator session is
// renamed to super first.
func EnsureSuper(api *tmux.API) error {
	api.SyncWaylandDisplay()
	if err := adoptRootSession(api); err != nil {
		return err
	}
	if !api.HasSession(SuperSessionName) {
		if _, err := api.Command("new-session", "-d", "-s", SuperSessionName, "-c", api.DefaultStartDirectory()); err != nil {
			return err
		}
	}
	if _, err := Manage(api, SuperSessionName, "super"); err != nil {
		return err
	}
	target := sessionTarget(SuperSessionName)
	if _, err := api.Command("set-option", "-w", "-u", "-t", target, "window-style"); err != nil {
		return err
	}
	for _, option := range [][2]string{{"pane-border-style", "fg=red"},
		{"pane-active-border-style", "fg=brightred"}} {
		if _, err := api.Command("set-option", "-w", "-t", target, option[0], option[1]); err != nil {
			return err
		}
	}
	panes, err := row(api, SuperSessionName)
	if err != nil {
		return err
	}
	for _, p := range panes {
		_, _ = api.Command("set-option", "-p", "-u", "-t", p.ID, "window-style")
		_, _ = api.Command("set-option", "-p", "-u", "-t", p.ID, "@root_mode")
		_, _ = api.Command("set-option", "-p", "-u", "-t", p.ID, "@peer_request")
	}
	keep := fmt.Sprintf("run-shell -b \"%s enforce super >/dev/null 2>&1\"", selfBinary(api))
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

// enforceSuper remakes the super session when its record exists and it is
// gone, and puts a renamed super back under its name.
func enforceSuper(api *tmux.API) error {
	if err := adoptRootSession(api); err != nil {
		return err
	}
	m, ok, err := lookup(SuperSessionName)
	if err != nil || !ok {
		return err
	}
	sessions, err := api.ListSessions(true)
	if err != nil {
		return err
	}
	for _, s := range sessions {
		if s.Name != SuperSessionName && sessionOption(api, s.Name, managedIDOption) == m.ID {
			if _, err := api.Command("rename-session", "-t", tmux.SessionTarget(s.Name), SuperSessionName); err != nil {
				return err
			}
		}
	}
	return EnsureSuper(api)
}
