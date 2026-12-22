package tmux

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestAgyIDFromTargetsPrefersConversationDBOverPresenceLock(t *testing.T) {
	got := agyIDFromTargets([]string{
		"/home/u/.gemini/antigravity-cli/presence/p-1.lock",
		"/home/u/.gemini/antigravity-cli/conversations/c-2.db",
	})
	if got != "c-2" {
		t.Fatalf("got %q, want c-2", got)
	}
	gotLock := agyIDFromTargets([]string{
		"/home/u/.gemini/antigravity-cli/presence/13dde610-20a2-49c3-a6f0-bd841ad97abd.lock",
	})
	if gotLock != "13dde610-20a2-49c3-a6f0-bd841ad97abd" {
		t.Fatalf("got %q, want lock uuid", gotLock)
	}
}

func TestPaneAgentResumeDetectsClaudeAndAgy(t *testing.T) {
	home := t.TempDir()
	api := NewAPI(map[string]string{"HOME": home})
	pane := Pane{PanePID: 100, CurrentPath: "/work"}

	// Claude via --resume flag
	procs := map[int]ProcessInfo{
		100: {PID: 100, Comm: "bash", Args: "bash"},
		101: {PID: 101, PPID: 100, Comm: "claude", Args: "claude --resume c-flag-1"},
	}
	children := map[int][]int{100: {101}}
	got := api.PaneAgentResume(pane, procs, children)
	if got.Kind != "claude" || got.ID != "c-flag-1" {
		t.Fatalf("claude flag resume = %+v, want claude/c-flag-1", got)
	}

	// Claude via ~/.claude/sessions/<pid>.json
	sessDir := filepath.Join(home, ".claude", "sessions")
	if err := os.MkdirAll(sessDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sessDir, strconv.Itoa(102)+".json"), []byte(`{"sessionId":"c-file-2"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	procs[102] = ProcessInfo{PID: 102, PPID: 100, Comm: "claude", Args: "claude"}
	children[100] = []int{102}
	got = api.PaneAgentResume(pane, procs, children)
	if got.Kind != "claude" || got.ID != "c-file-2" {
		t.Fatalf("claude session file resume = %+v, want claude/c-file-2", got)
	}

	// Agy via --conversation flag
	procs[103] = ProcessInfo{PID: 103, PPID: 100, Comm: "agy", Args: "agy --conversation a-flag-3"}
	children[100] = []int{103}
	got = api.PaneAgentResume(pane, procs, children)
	if got.Kind != "agy" || got.ID != "a-flag-3" {
		t.Fatalf("agy flag resume = %+v, want agy/a-flag-3", got)
	}
}
