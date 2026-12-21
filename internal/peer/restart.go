package peer

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/ryangerardwilson/tesseract/internal/snapshot"
	"github.com/ryangerardwilson/tesseract/internal/tmux"
)

// RestartSessions restarts every live agent pane and resumes its conversation.
// The pane named by TMUX_PANE is left alone. A pane whose conversation id
// cannot be read is left running. The return is the number of panes left
// running because their id was missing, and an error only when tmux fails.
func RestartSessions(api *tmux.API, out io.Writer) (int, error) {
	panes, err := api.ListPanes("")
	if err != nil {
		return 0, err
	}
	processes, children := api.ProcessTree()
	here := api.Env["TMUX_PANE"]
	left := 0
	restarted := 0
	restartedSessions := make([]string, 0)
	seenSession := map[string]bool{}
	for _, pane := range panes {
		if pane.SessionName == tmux.IndexSessionName {
			continue
		}
		if api.PaneAgentProcessPID(pane, processes, children) == 0 {
			continue
		}
		address := paneAddress(panes, pane)
		if here != "" && pane.PaneID == here {
			fmt.Fprintf(out, "%s\tskipped: this pane\n", address)
			continue
		}
		command, dir, ok := restartCommand(api, pane, processes, children)
		if !ok {
			fmt.Fprintf(out, "%s\tleft running: no conversation id\n", address)
			left++
			continue
		}
		_ = snapshot.MarkRestoredSeen(api.Env["HOME"], []string{pane.SessionName}, time.Now())
		if err := respawnAgent(api, pane.PaneID, dir, command); err != nil {
			return left, err
		}
		if !seenSession[pane.SessionName] {
			seenSession[pane.SessionName] = true
			restartedSessions = append(restartedSessions, pane.SessionName)
		}
		fmt.Fprintf(out, "%s\trestarted\n", address)
		restarted++
	}
	if len(restartedSessions) > 0 {
		_ = snapshot.MarkRestoredSeen(api.Env["HOME"], restartedSessions, time.Now())
	}
	if restarted == 0 && left == 0 {
		fmt.Fprintln(out, "no agent sessions to restart")
	}
	return left, nil
}

func paneAddress(panes []tmux.Pane, pane tmux.Pane) string {
	position := 0
	for _, other := range panes {
		if other.SessionName == pane.SessionName && other.WindowIndex == pane.WindowIndex {
			position++
			if other.PaneID == pane.PaneID {
				return fmt.Sprintf("%s %d", pane.SessionName, position)
			}
		}
	}
	return pane.SessionName
}

func restartCommand(api *tmux.API, pane tmux.Pane, processes map[int]tmux.ProcessInfo, children map[int][]int) (string, string, bool) {
	resume := api.PaneAgentResume(pane, processes, children)
	switch resume.Kind {
	case "grok":
		if resume.ID == "" {
			return "", "", false
		}
		dir := resume.Workspace
		if dir == "" {
			dir = pane.CurrentPath
		}
		return shellFallback("grok --resume " + tmux.ShellQuote(resume.ID)), dir, true
	case "codex":
		if resume.ID == "" {
			return "", "", false
		}
		command := "codex"
		if profile := api.PaneCodexProfile(pane, processes, children); profile != "" {
			command += " --profile " + tmux.ShellQuote(profile)
		}
		command += " resume " + tmux.ShellQuote(resume.ID)
		return shellFallback(command), pane.CurrentPath, true
	}
	if id := agyResumeID(api, pane, processes, children); id != "" {
		return shellFallback("agy --conversation " + tmux.ShellQuote(id)), pane.CurrentPath, true
	}
	if id := claudeResumeID(api, pane, processes, children); id != "" {
		return shellFallback("claude --resume " + tmux.ShellQuote(id)), pane.CurrentPath, true
	}
	return "", "", false
}

func claudeResumeID(api *tmux.API, pane tmux.Pane, processes map[int]tmux.ProcessInfo, children map[int][]int) string {
	for _, process := range paneProcesses(api, pane, processes, children) {
		if !isClaudeComm(process) {
			continue
		}
		if id := flagArg(process.Args, "--resume", "-r"); id != "" {
			return id
		}
		if id := claudeIDFromSessionFile(api, process.PID); id != "" {
			return id
		}
		if id := claudeIDFromFDs(process.PID); id != "" {
			return id
		}
	}
	return ""
}

func paneProcesses(api *tmux.API, pane tmux.Pane, processes map[int]tmux.ProcessInfo, children map[int][]int) []tmux.ProcessInfo {
	_ = api
	var out []tmux.ProcessInfo
	var walk func(int)
	walk = func(pid int) {
		if process, ok := processes[pid]; ok {
			out = append(out, process)
		}
		for _, child := range children[pid] {
			walk(child)
		}
	}
	walk(pane.PanePID)
	return out
}

func isClaudeComm(process tmux.ProcessInfo) bool {
	if process.Comm == "claude" {
		return true
	}
	args := process.Args
	return strings.Contains(args, "/bin/claude") || strings.Contains(args, "/claude ") || strings.HasSuffix(args, "/claude")
}

func resumeArg(args string) string {
	fields := strings.Fields(args)
	for i, field := range fields {
		if field == "--resume" && i+1 < len(fields) && fields[i+1] != "" && fields[i+1][0] != '-' {
			return fields[i+1]
		}
		if strings.HasPrefix(field, "--resume=") {
			return strings.TrimPrefix(field, "--resume=")
		}
	}
	return ""
}

func shellFallback(command string) string {
	return `"${SHELL:-/bin/sh}" -lc ` + tmux.ShellQuote(command) + `; exec "${SHELL:-/bin/sh}"`
}

func respawnAgent(api *tmux.API, pane, dir, command string) error {
	args := []string{"respawn-pane", "-k", "-t", pane}
	if dir != "" {
		args = append(args, "-c", dir)
	}
	args = append(args, command)
	_, err := api.Command(args...)
	return err
}
