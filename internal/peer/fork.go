package peer

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"syscall"

	"github.com/ryangerardwilson/tesseract/internal/tmux"
)

// ForkUsage is the shape of tesseract fork.
const ForkUsage = "tesseract fork <session> <position> [<agent>]"

// forkExec replaces this process with k2so. Tests record the call instead.
var forkExec = syscall.Exec

// ForkCommand is tesseract fork <session> <position> [<agent>]. With two
// arguments, this process becomes k2so fork <session> <position>. With a third
// <agent> argument, it opens a new pane in <session> running k2so fork
// <session> <position> <agent> and prints the new pane id.
func ForkCommand(args []string, api *tmux.API, out, errOut io.Writer) int {
	if len(args) == 3 {
		paneID, err := forkAgent(api, args[0], args[1], args[2])
		if err != nil {
			fmt.Fprintln(errOut, "tesseract fork:", err)
			return 1
		}
		fmt.Fprintln(out, paneID)
		return 0
	}
	if err := Fork(api, args); err != nil {
		fmt.Fprintln(errOut, "tesseract fork:", err)
		return 1
	}
	return 0
}

// Fork checks the address and this pane and then execs k2so fork with the
// address, so the agent k2so starts takes this pane. The address is the
// one tesseract resolve peer takes, and super is not a target. It refuses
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
	bin, err := resolveK2soBin(api)
	if err != nil {
		return err
	}
	if err := forkExec(bin, []string{"k2so", "fork", args[0], strconv.Itoa(position)}, envList(api)); err != nil {
		return fmt.Errorf("exec %s: %w", bin, err)
	}
	return nil
}

// forkAgent validates the target agent and source peer, checks with k2so that
// the source has a live conversation to fork, adds a new pane at the right of
// the source's managed session row, and starts k2so fork there while leaving
// the source pane running.
func forkAgent(api *tmux.API, session, rawPos, agent string) (string, error) {
	if api.Env["C3PO_SESSION"] != "" {
		return "", errors.New("this shell is inside a harness session; run tesseract fork from a shell pane or tmux binding")
	}
	if session == SuperSessionName {
		return "", errors.New("super is not a fork target")
	}
	position, err := strconv.Atoi(rawPos)
	if err != nil || position < 1 {
		return "", fmt.Errorf("position %q is not a positive number; valid shape: %s", rawPos, ForkUsage)
	}
	if !validForkAgent(agent) {
		return "", fmt.Errorf("unknown agent %q; expected claude, grok, agy, or codex", agent)
	}
	if _, err := Resolve(api, session, position); err != nil {
		return "", err
	}
	bin, err := resolveK2soBin(api)
	if err != nil {
		return "", err
	}
	if _, err := k2so(api, "fork", "--check", session, strconv.Itoa(position), agent); err != nil {
		return "", err
	}
	newPane, err := AddPane(api, session, "")
	if err != nil {
		return "", err
	}
	cmd := strings.Join([]string{
		tmux.ShellQuote(bin),
		"fork",
		tmux.ShellQuote(session),
		strconv.Itoa(position),
		tmux.ShellQuote(agent),
	}, " ")
	if err := respawnAgent(api, newPane, "", shellFallback(cmd)); err != nil {
		return "", err
	}
	_, _ = api.Command("select-pane", "-t", newPane)
	return newPane, nil
}

func validForkAgent(agent string) bool {
	switch agent {
	case "claude", "grok", "agy", "codex":
		return true
	default:
		return false
	}
}

func resolveK2soBin(api *tmux.API) (string, error) {
	if bin := api.Env["K2SO_BIN"]; bin != "" {
		return bin, nil
	}
	bin, err := lookPath(api, "k2so")
	if err != nil {
		return "", errors.New("k2so is not on PATH")
	}
	return bin, nil
}
