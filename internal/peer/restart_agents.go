package peer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ryangerardwilson/tesseract/internal/tmux"
)

func agyResumeID(api *tmux.API, pane tmux.Pane, processes map[int]tmux.ProcessInfo, children map[int][]int) string {
	for _, process := range paneProcesses(api, pane, processes, children) {
		if !isAgyComm(process) {
			continue
		}
		if id := agyIDFromFDs(process.PID); id != "" {
			return id
		}
		if id := flagArg(process.Args, "--conversation", "--resume", "-r"); id != "" {
			return id
		}
	}
	return ""
}

func isAgyComm(process tmux.ProcessInfo) bool {
	if process.Comm == "agy" {
		return true
	}
	args := strings.TrimSpace(process.Args)
	return args == "agy" ||
		strings.HasPrefix(args, "agy ") ||
		strings.Contains(args, "/bin/agy") ||
		strings.Contains(args, "/agy ") ||
		strings.HasSuffix(args, "/agy")
}

func agyIDFromFDs(pid int) string {
	return agyIDFromTargets(procFDTargets(pid))
}

func agyIDFromTargets(targets []string) string {
	presenceID := ""
	for _, target := range targets {
		clean := filepath.ToSlash(strings.TrimSuffix(target, " (deleted)"))
		if id := trimSuffixMatch(clean, "/conversations/", ".db", ".db-wal", ".db-shm"); id != "" {
			return id
		}
		if presenceID == "" {
			if id := trimSuffixMatch(clean, "/presence/", ".lock"); id != "" {
				presenceID = id
			}
		}
	}
	return presenceID
}

func claudeIDFromSessionFile(api *tmux.API, pid int) string {
	if pid <= 0 {
		return ""
	}
	home := strings.TrimSpace(api.Env["HOME"])
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	if home == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(home, ".claude", "sessions", strconv.Itoa(pid)+".json"))
	if err != nil {
		return ""
	}
	var meta struct {
		SessionID string `json:"sessionId"`
	}
	if json.Unmarshal(data, &meta) != nil {
		return ""
	}
	return strings.TrimSpace(meta.SessionID)
}

func claudeIDFromFDs(pid int) string {
	for _, target := range procFDTargets(pid) {
		clean := filepath.ToSlash(strings.TrimSuffix(target, " (deleted)"))
		idx := strings.Index(clean, "/.claude/projects/")
		if idx < 0 || !strings.HasSuffix(clean, ".jsonl") {
			continue
		}
		base := strings.TrimSuffix(filepath.Base(clean), ".jsonl")
		if base != "" && !strings.Contains(base, "/") {
			return base
		}
	}
	return ""
}

func procFDTargets(pid int) []string {
	if pid <= 0 {
		return nil
	}
	fdDir := filepath.Join("/proc", strconv.Itoa(pid), "fd")
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return nil
	}
	targets := make([]string, 0, len(entries))
	for _, entry := range entries {
		if target, err := os.Readlink(filepath.Join(fdDir, entry.Name())); err == nil {
			targets = append(targets, target)
		}
	}
	return targets
}

func trimSuffixMatch(path, marker string, suffixes ...string) string {
	idx := strings.Index(path, marker)
	if idx < 0 {
		return ""
	}
	rest := path[idx+len(marker):]
	if strings.Contains(rest, "/") {
		return ""
	}
	for _, suf := range suffixes {
		if strings.HasSuffix(rest, suf) {
			id := strings.TrimSuffix(rest, suf)
			if id != "" {
				return id
			}
		}
	}
	return ""
}

func flagArg(args string, flags ...string) string {
	fields := strings.Fields(args)
	for i, field := range fields {
		for _, fl := range flags {
			if field == fl && i+1 < len(fields) && fields[i+1] != "" && fields[i+1][0] != '-' {
				return fields[i+1]
			}
			if strings.HasPrefix(field, fl+"=") {
				val := strings.TrimPrefix(field, fl+"=")
				if val != "" {
					return val
				}
			}
		}
	}
	return ""
}
