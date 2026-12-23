package harness

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/brokerwire"
)

// agentCLIWait bounds one brokered Antigravity or Claude run. A login that
// cannot be answered must not hang the Session, and a real investigation
// can take longer than the aws limit.
const agentCLIWait = 2 * time.Hour

// agentCLIStdinLimit is the most stdin a brokered run accepts.
const agentCLIStdinLimit = 8 << 20

// agentCLIs are the operator programs a Session reaches through the broker
// because their login lives in the desktop keyring, which the sandbox hides.
var agentCLIs = []string{"agy", "claude"}

// agentCLICommand is k2so harness agy, and a headless claude start from
// inside a Session. Inside a Session the broker runs the operator's program
// outside the sandbox. Outside a Session it runs the program on PATH.
func agentCLICommand(name string, args []string, stdout, stderr io.Writer) int {
	if brokerwire.Socket() != "" {
		stdin, err := agentCLIStdin()
		if err != nil {
			fmt.Fprintln(stderr, "c3po:", err)
			return 1
		}
		return toBrokerWith("agentcli", append([]string{name}, args...), stdin, stdout, stderr)
	}
	bin, err := agentBinary(name, os.Getenv("PATH"))
	if err != nil {
		fmt.Fprintln(stderr, "c3po:", err)
		return 127
	}
	err = syscall.Exec(bin, append([]string{name}, args...), os.Environ())
	fmt.Fprintln(stderr, "c3po: exec:", err)
	return 127
}

// headlessPrint reports whether args ask for one printed turn. Flags after
// -- are the prompt's, not the CLI's.
func headlessPrint(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == "-p" || arg == "--print" || arg == "--prompt" || strings.HasPrefix(arg, "--print=") || strings.HasPrefix(arg, "--prompt=") {
			return true
		}
	}
	return false
}

func agentCLIStdin() ([]byte, error) {
	info, err := os.Stdin.Stat()
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeCharDevice != 0 {
		return nil, nil
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, agentCLIStdinLimit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > agentCLIStdinLimit {
		return nil, fmt.Errorf("stdin is longer than %d bytes", agentCLIStdinLimit)
	}
	return data, nil
}

// agentCLI runs the operator's agy or claude outside the sandbox, so the
// run can read the desktop keyring. The Session never dials the bus.
func (b *Broker) agentCLI(s *Session, req brokerwire.Request, stdout, stderr io.Writer) int {
	if len(req.Args) == 0 || (req.Args[0] != "agy" && req.Args[0] != "claude") {
		fmt.Fprintln(stderr, "c3po: broker: agentcli runs only agy, claude")
		return 2
	}
	name, argv := req.Args[0], req.Args[1:]
	detail := strings.Join(req.Args, " ")
	code, err := b.runAgentCLI(name, argv, s.requestDir(req.Dir), req.Stdin, stdout, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "c3po: broker: %s\n", err)
		if err := refuseStep(s.ID, "run", detail, "agentcli", err.Error()); err != nil {
			fmt.Fprintf(stderr, "c3po: broker: record: %s\n", err)
		}
		return 127
	}
	checks := []Check{{Name: "agentcli", Result: "allowed"}, exitCheck(code), lever(leverReversible)}
	if err := recordStep(s.ID, "run", "executed", detail, checks); err != nil {
		fmt.Fprintf(stderr, "c3po: broker: record: %s\n", err)
	}
	return code
}

func (b *Broker) runAgentCLI(name string, argv []string, dir string, stdin []byte, stdout, stderr io.Writer) (int, error) {
	env := operatorEnv(b.Env)
	bin, err := agentBinary(name, envValue(env, "PATH"))
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), agentCLIWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, argv...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdin = bytes.NewReader(stdin)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	return exitCode(cmd.Wait()), nil
}
