package peer

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

// ForkUsage is the shape of tesseract fork.
const ForkUsage = "tesseract fork <session> <position> [<agent>]"

// forkExec replaces this process with k2so. Tests record the call instead.
var forkExec = syscall.Exec

// ForkCommand is tesseract fork <session> <position> [<agent>]. Both forms
// replace this process with k2so fork, so the agent takes this pane.
func ForkCommand(args []string, api *tmux.API, out, errOut io.Writer) int {
	var err error
	if len(args) == 3 {
		err = forkAgent(api, args[0], args[1], args[2])
	} else {
		err = Fork(api, args)
	}
	if err != nil {
		fmt.Fprintln(errOut, "tesseract fork:", err)
		return 1
	}
	return 0
}

// Fork checks the address and this pane and then execs k2so fork with the
// address, so the agent k2so starts takes this pane. The address is the
// one tesseract resolve peer takes, including super. It refuses inside a
// harness Session, outside tmux, in a pane tmux does not know, and for an
// address that resolves to no peer. It never calls tesseract fork, makes a
// session, or touches another pane: k2so starts the agent.
func Fork(api *tmux.API, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("valid shape: %s", ForkUsage)
	}
	position, err := strconv.Atoi(args[1])
	if err != nil || position < 1 {
		return fmt.Errorf("position %q is not a positive number; valid shape: %s", args[1], ForkUsage)
	}
	if api.Env["C3PO_SESSION"] != "" {
		return errors.New("this shell is inside a harness session; the operator runs tesseract fork from a shell pane")
	}
	pane := api.Env["TMUX_PANE"]
	if api.Env["TMUX"] == "" || pane == "" {
		return errors.New("this is not a tmux pane; run it in the pane the fork should open in")
	}
	if _, err := PaneSession(api, pane); err != nil {
		return err
	}
	if _, err := Resolve(api, args[0], position); err != nil {
		return err
	}
	bin, argvPrefix, err := resolveK2soBin(api)
	if err != nil {
		return err
	}
	api.SyncWaylandDisplay()
	if err := forkExec(bin, append(argvPrefix, "fork", args[0], strconv.Itoa(position)), envList(api)); err != nil {
		return fmt.Errorf("exec %s: %w", bin, err)
	}
	return nil
}

// forkAgent validates the target agent and source peer, checks with k2so that
// the source has a live conversation to fork, and execs k2so fork in this
// process so the target agent takes this pane. The source pane keeps running.
func forkAgent(api *tmux.API, session, rawPos, agent string) error {
	if api.Env["C3PO_SESSION"] != "" {
		return errors.New("this shell is inside a harness session; the operator runs tesseract fork from a shell pane")
	}
	position, err := strconv.Atoi(rawPos)
	if err != nil || position < 1 {
		return fmt.Errorf("position %q is not a positive number; valid shape: %s", rawPos, ForkUsage)
	}
	if !validForkAgent(agent) {
		return fmt.Errorf("unknown agent %q; expected claude, grok, agy, or codex", agent)
	}
	pane := api.Env["TMUX_PANE"]
	if api.Env["TMUX"] == "" || pane == "" {
		return errors.New("this is not a tmux pane; run it in the pane the fork should open in")
	}
	if _, err := PaneSession(api, pane); err != nil {
		return err
	}
	if _, err := Resolve(api, session, position); err != nil {
		return err
	}
	bin, argvPrefix, err := resolveK2soBin(api)
	if err != nil {
		return err
	}
	if _, err := k2so(api, "fork", "--check", session, strconv.Itoa(position), agent); err != nil {
		return err
	}
	api.SyncWaylandDisplay()
	if err := forkExec(bin, append(argvPrefix, "fork", session, strconv.Itoa(position), agent), envList(api)); err != nil {
		return fmt.Errorf("exec %s: %w", bin, err)
	}
	return nil
}

func validForkAgent(agent string) bool {
	switch agent {
	case "claude", "grok", "agy", "codex":
		return true
	default:
		return false
	}
}

func resolveK2soBin(api *tmux.API) (string, []string, error) {
	if bin := api.Env["K2SO_BIN"]; bin != "" {
		return bin, []string{"k2so"}, nil
	}
	if bin := api.Env["MF_BIN"]; bin != "" {
		return bin, []string{"mf", "k2so"}, nil
	}
	if self, err := os.Executable(); err == nil && filepath.Base(self) == "mf" {
		return self, []string{"mf", "k2so"}, nil
	}
	if bin, err := lookPath(api, "mf"); err == nil {
		return bin, []string{"mf", "k2so"}, nil
	}
	bin, err := lookPath(api, "k2so")
	if err != nil {
		return "", nil, errors.New("mf is not on PATH")
	}
	return bin, []string{"k2so"}, nil
}
