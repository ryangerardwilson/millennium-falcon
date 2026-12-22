package tmux

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (api *API) agyResumeIDFromProcess(process ProcessInfo) string {
	if id := agyIDFromTargets(processFDTargets(process.PID)); id != "" {
		return id
	}
	return flagArg(process.Args, "--conversation", "--resume", "-r")
}

func (api *API) claudeResumeIDFromProcess(process ProcessInfo) string {
	if id := flagArg(process.Args, "--resume", "-r"); id != "" {
		return id
	}
	if id := api.claudeIDFromSessionFile(process.PID); id != "" {
		return id
	}
	return claudeIDFromTargets(processFDTargets(process.PID))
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

func claudeIDFromTargets(targets []string) string {
	for _, target := range targets {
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

func (api *API) claudeIDFromSessionFile(pid int) string {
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
