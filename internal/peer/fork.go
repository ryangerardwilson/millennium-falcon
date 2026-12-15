package peer

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"syscall"

	"github.com/ryangerardwilson/tesseract/internal/tmux"
)

// ForkUsage is the shape of tesseract fork.
const ForkUsage = "tesseract fork <session> <position>"

// forkExec replaces this process with c3po. Tests record the call instead.
var forkExec = syscall.Exec

// ForkCommand is tesseract fork <session> <position>. It prints why it
// refused and returns 1; on success this process is c3po and it does not
// return.
func ForkCommand(args []string, api *tmux.API, errOut io.Writer) int {
	if err := Fork(api, args); err != nil {
		fmt.Fprintln(errOut, "tesseract fork:", err)
		return 1
	}
	return 0
}

// Fork checks the address and this pane and then execs c3po fork with the
// address, so the agent c3po starts takes this pane. The address is the
// one tesseract resolve peer takes, and root is not a target. It refuses
// inside a harness Session, outside tmux, in a pane tmux does not know, and
// for an address that resolves to no peer. It never calls tesseract fork,
// makes a session, or touches another pane: c3po starts the agent.
func Fork(api *tmux.API, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("valid shape: %s", ForkUsage)
	}
	position, err := strconv.Atoi(args[1])
	if err != nil || position < 1 {
		return fmt.Errorf("position %q is not a positive number; valid shape: %s", args[1], ForkUsage)
	}
	if args[0] == "root" {
		return errors.New("root is not a fork target")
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
	bin := api.Env["C3PO_BIN"]
	if bin == "" {
		if bin, err = lookPath(api, "c3po"); err != nil {
			return errors.New("c3po is not on PATH")
		}
	}
	if err := forkExec(bin, []string{"c3po", "fork", args[0], strconv.Itoa(position)}, envList(api)); err != nil {
		return fmt.Errorf("exec %s: %w", bin, err)
	}
	return nil
}
