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

// forkExec replaces this process with k2so. Tests record the call instead.
var forkExec = syscall.Exec

// ForkCommand is tesseract fork <session> <position>. It prints why it
// refused and returns 1; on success this process is k2so and it does not
// return.
func ForkCommand(args []string, api *tmux.API, errOut io.Writer) int {
	if err := Fork(api, args); err != nil {
		fmt.Fprintln(errOut, "tesseract fork:", err)
		return 1
	}
	return 0
}

// Fork checks the address and this pane and then execs k2so fork with the
// address, so the agent k2so starts takes this pane. The address is the
// one tesseract resolve peer takes, and root is not a target. It refuses
// inside a harness Session, outside tmux, in a pane tmux does not know, and
// for an address that resolves to no peer. It never calls tesseract fork,
// makes a session, or touches another pane: k2so starts the agent.
func Fork(api *tmux.API, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("valid shape: %s", ForkUsage)
	}
	position, err := strconv.Atoi(args[1])
	if err != nil || position < 1 {
		return fmt.Errorf("position %q is not a positive number; valid shape: %s", args[1], ForkUsage)
	}
	if args[0] == SuperSessionName {
		return errors.New("super is not a fork target")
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
	bin := api.Env["K2SO_BIN"]
	if bin == "" {
		if bin, err = lookPath(api, "k2so"); err != nil {
			return errors.New("k2so is not on PATH")
		}
	}
	if err := forkExec(bin, []string{"k2so", "fork", args[0], strconv.Itoa(position)}, envList(api)); err != nil {
		return fmt.Errorf("exec %s: %w", bin, err)
	}
	return nil
}
