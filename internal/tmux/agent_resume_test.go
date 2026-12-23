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

func TestAgyPaneTextShowsWorking(t *testing.T) {
	rule := "────────────────────────────────────────────────────────────"
	tests := []struct {
		name string
		text string
		want bool
	}{
		{
			name: "working with spinner tip and esc to cancel footer",
			text: "○ Thought for 10.7s\n● Running (cmd)\n⣻  Reading file...\n└ Tip: Use /settings to configure your environment.\n" + rule + "\n>\n" + rule + "\nesc to cancel                    auto · Gemini Neon · high\n",
			want: true,
		},
		{
			name: "working with esc to cancel footer while streaming",
			text: "Streaming answer text\n" + rule + "\n>\n" + rule + "\nesc to cancel                    auto · Gemini Neon · high\n",
			want: true,
		},
		{
			name: "working with braille spinner above composer even if footer truncated",
			text: "● Running (cmd)\n⣾  Running command...\n" + rule + "\n>\n" + rule + "\nauto · Gemini Neon · high\n",
			want: true,
		},
		{
			name: "monitoring with active background timer in tray and footer task count",
			text: "Monitoring run 50775091383 now.\n" + rule + "\n>\n" + rule + "\n  ● [14:11:58] 3m timer running\n" + rule + "\n? for shortcuts                auto · Gemini Neon · high · 1 task(s) · /tasks\n",
			want: true,
		},
		{
			name: "monitoring with active background timer when footer is clipped",
			text: "Monitoring run 50775091383 now.\n" + rule + "\n>\n" + rule + "\n  ● [14:11:58] 3m timer running\n",
			want: true,
		},
		{
			name: "monitoring with active background task in tray and truncated footer",
			text: "Monitoring run.\n" + rule + "\n>\n" + rule + "\n  ● [14:12:58] c3po slack 1 list running\n" + rule + "\n? for shortcuts\n",
			want: true,
		},
		{
			name: "running background command in tray with truncated path and no footer",
			text: "  Dry-run ECS task 2daf068ea18b498e9d4e13846462da52 is running on ade-\n  rebuild. waiting for the dry-run report before running the live\n  import.\n\n" + rule + "\n>\n" + rule + "\n  ● [13:03:35] SCRATCH=/home/ryan/.local/state/k2so/harness/session... running\n",
			want: true,
		},
		{
			name: "working with queued follow-up message above composer and queued footer",
			text: "● Ran 5 commands\n⢿  Running command...\n└ Tip: Press ctrl+g to open an external editor for long prompts.\n▸ if not, get this done (alt+m to send immediately)\n" + rule + "\n>\n" + rule + "\n  Press up to edit queued messages                 auto · Gemini Neon · high\n",
			want: true,
		},
		{
			name: "working with queued follow-up message above composer even if footer truncated",
			text: "● Ran 5 commands\n⢿  Running command...\n└ Tip: Press ctrl+g to open an external editor for long prompts.\n▸ if not, get this done (alt+m to send immediately)\n" + rule + "\n>\n" + rule + "\nauto · Gemini Neon · high\n",
			want: true,
		},
		{
			name: "idle agy prompt",
			text: "Done.\n" + rule + "\n>\n" + rule + "\n/? for shortcuts                 auto · Gemini Neon · high\n",
			want: false,
		},
		{
			name: "idle agy transcript mentioning esc to cancel spinner and quoted timer tray",
			text: "Notice esc to cancel on the footer and ⣻ Reading file...\n" + rule + "\n>\n" + rule + "\n  ● [14:11:58] 3m timer running\nAll checks passed.\n" + rule + "\n>\n" + rule + "\n/? for shortcuts                 auto · Gemini Neon · high\n",
			want: false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := agyPaneTextShowsWorking(test.text); got != test.want {
				t.Fatalf("agyPaneTextShowsWorking() = %v, want %v", got, test.want)
			}
		})
	}
}
