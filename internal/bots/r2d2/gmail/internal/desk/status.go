package desk

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

type runStatus struct {
	Running   bool   `json:"running"`
	Task      string `json:"task,omitempty"`
	StartedAt string `json:"started_at"`
}

func (e Env) statusFile() string {
	return filepath.Join(paths.Resolve(e.home()).StateDir(), "gmail", "status.json")
}

// beginRunStatus records that a background Gmail task is active so the top bar
// displays a live indicator (e.g. [gmail clean:1.250s]), and returns a cleanup
// function that clears the indicator when the task finishes.
func (e Env) beginRunStatus(task string) func() {
	path := e.statusFile()
	writeRunStatus(path, runStatus{
		Running:   true,
		Task:      task,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
	})
	return func() {
		writeRunStatus(path, runStatus{})
	}
}

func writeRunStatus(path string, st runStatus) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	body, err := json.Marshal(st)
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(body, '\n'), 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}
