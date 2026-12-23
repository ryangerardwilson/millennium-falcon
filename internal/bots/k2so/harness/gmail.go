package harness

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/brokerwire"
)

const gmailWait = 2 * time.Minute

// gmailOp runs the operator's c3po gmail with req.Args outside the sandbox so
// confined Sessions can read, preview, draft, send, and reply through Gmail
// without exposing c3po.sqlite or OAuth token files to the sandbox.
func (b *Broker) gmailOp(s *Session, req brokerwire.Request, stdout, stderr io.Writer) int {
	detail := gmailStepDetail(req.Args)
	code, err := b.runGmail(req.Args, or(req.Dir, s.Worktree), stdout, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "c3po: broker: %s\n", err)
		if err := refuseStep(s.ID, "run", detail, "gmail", err.Error()); err != nil {
			fmt.Fprintf(stderr, "c3po: broker: record: %s\n", err)
		}
		return 127
	}
	checks := []Check{{Name: "gmail", Result: "allowed"}, exitCheck(code), lever(leverReversible)}
	if err := recordStep(s.ID, "run", "executed", detail, checks); err != nil {
		fmt.Fprintf(stderr, "c3po: broker: record: %s\n", err)
	}
	return code
}

func (b *Broker) runGmail(args []string, dir string, stdout, stderr io.Writer) (int, error) {
	env := operatorEnv(b.Env)
	bin, err := agentBinary("c3po", envValue(env, "PATH"))
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), gmailWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, append([]string{"gmail"}, args...)...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	return exitCode(cmd.Wait()), nil
}

// gmailStepDetail formats the command for harness_step while redacting inline
// message bodies passed after "body" (keeping "body from <path>").
func gmailStepDetail(args []string) string {
	redacted := make([]string, 0, len(args)+2)
	redacted = append(redacted, "c3po", "gmail")
	for i := 0; i < len(args); i++ {
		redacted = append(redacted, args[i])
		if args[i] == "body" && i+1 < len(args) && args[i+1] != "from" {
			redacted = append(redacted, "<redacted>")
			i++
		}
	}
	return strings.Join(redacted, " ")
}
