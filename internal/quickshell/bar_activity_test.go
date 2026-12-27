package quickshell

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBarActivityFormatsProcessNameAndTimer(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	files := []struct {
		rel       string
		withClean bool
	}{
		{rel: filepath.Join("..", "..", "desktop", "omarchy", "bar", "modules", "tesseract.activity.qml"), withClean: true},
		{rel: filepath.Join("..", "..", "desktop", "quickshell", "omarchy-bar", "shell.qml"), withClean: false},
	}
	for _, f := range files {
		t.Run(filepath.Base(f.rel), func(t *testing.T) {
			raw, err := os.ReadFile(f.rel)
			if err != nil {
				t.Fatalf("read %s: %v", f.rel, err)
			}
			js := extractJSFunctions(string(raw), []string{
				"padNumber", "formatElapsed", "formatLooptabElapsed",
				"looptabElapsedMillis", "looptabProcessName", "looptabStatusText",
			})
			if !strings.Contains(js, "function looptabProcessName") {
				t.Fatalf("%s missing looptabProcessName", f.rel)
			}
			harness := `
const root = {
  nowMs: Date.parse("2026-12-22T04:40:10.500Z"),
  looptabNowMs: Date.parse("2026-12-22T04:40:10.500Z"),
  clean: { running: true, started_at: "2026-12-22T04:40:05.000Z" },
  gmail: { running: true, task: "gmail clean", started_at: "2026-12-22T04:40:08.000Z" },
  c3po: { running: true, task: "c3po release", started_at: "2026-12-22T04:40:09.000Z" },
  padNumber: (...a) => padNumber(...a),
  formatLooptabElapsed: (...a) => (typeof formatLooptabElapsed === "function" ? formatLooptabElapsed(...a) : formatElapsed(...a)),
  looptabElapsedMillis: (...a) => looptabElapsedMillis(...a),
  looptabProcessName: (...a) => looptabProcessName(...a),
};
` + js + `
const out = looptabStatusText([
  { job_id: "j1", command: ["/home/u/.local/bin/l337", "harvest"], started_at: "2026-12-22T04:40:00.000Z" },
  { job_id: "j2", agent: "@codex", started_at: "2026-12-22T04:38:00.000Z" },
  { job_id: "j3", action_display: "c3po gmail tidy ? c3po notify", started_at: "2026-12-22T04:40:09.250Z" },
]);
process.stdout.write(out);
`
			cmd := exec.Command("node", "-e", harness)
			gotBytes, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("node eval %s: %v\n%s", f.rel, err, gotBytes)
			}
			got := string(gotBytes)
			want := "[l337 harvest:10.500s] [codex:2:10.500] [c3po gmail:1.250s]"
			if f.withClean {
				want += " [clean:5.500s]"
			}
			want += " [gmail clean:2.500s] [c3po release:1.500s]"
			if got != want {
				t.Fatalf("%s status = %q, want %q", f.rel, got, want)
			}
		})
	}
}

func TestBarActivityUnseenCountsFinishedAgentsNotTotalPanes(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	path := filepath.Join("..", "..", "desktop", "omarchy", "bar", "modules", "tesseract.activity.qml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	js := extractJSFunctions(string(raw), []string{"heldAgentCounts"})
	if !strings.Contains(js, "function heldAgentCounts") {
		t.Fatalf("%s missing heldAgentCounts", path)
	}
	harness := `
let fakeNow = 100000;
Date.now = () => fakeNow;
const root = {
  agentWorkingHoldMs: 9000,
  sessionWorkingUntil: {},
  sessionPeakWorking: {},
};
` + js + `
const assertEq = (label, got, want) => {
  if (got !== want) {
    console.error(label + ": got " + got + ", want " + want);
    process.exit(1);
  }
};

// 5 agent panes open, only 1 works detached, then finishes -> 1 completed diamond (not 5).
let r = heldAgentCounts({ sessions: [{ name: "alpha", attached: 0, agent_total: 5, agent_working: 1, agent_unseen: 0 }] });
assertEq("1 working", r.working, 1);
assertEq("0 unseen while working", r.unseen, 0);

fakeNow += 10000;
r = heldAgentCounts({ sessions: [{ name: "alpha", attached: 0, agent_total: 5, agent_working: 0, agent_unseen: 1 }] });
assertEq("0 working after hold", r.working, 0);
assertEq("1 unseen for 1-of-5 finished", r.unseen, 1);

// Next poll stays at 1 completed diamond.
fakeNow += 1000;
r = heldAgentCounts({ sessions: [{ name: "alpha", attached: 0, agent_total: 5, agent_working: 0, agent_unseen: 1 }] });
assertEq("stable 1 unseen", r.unseen, 1);

// Attaching clears unseen and resets peak.
fakeNow += 1000;
r = heldAgentCounts({ sessions: [{ name: "alpha", attached: 1, agent_total: 5, agent_working: 0, agent_unseen: 0 }] });
assertEq("cleared after attach", r.unseen, 0);

// 2 of 5 agents work detached, stagger to finish -> 2 completed diamonds.
fakeNow += 1000;
heldAgentCounts({ sessions: [{ name: "alpha", attached: 0, agent_total: 5, agent_working: 2, agent_unseen: 0 }] });
fakeNow += 1000;
heldAgentCounts({ sessions: [{ name: "alpha", attached: 0, agent_total: 5, agent_working: 1, agent_unseen: 0 }] });
fakeNow += 10000;
r = heldAgentCounts({ sessions: [{ name: "alpha", attached: 0, agent_total: 5, agent_working: 0, agent_unseen: 1 }] });
assertEq("2 unseen for 2-of-5 finished", r.unseen, 2);

// Fresh bar startup with already-unseen 5-agent session falls back to 1 (not 5).
root.sessionWorkingUntil = {};
root.sessionPeakWorking = {};
r = heldAgentCounts({ sessions: [{ name: "beta", attached: 0, agent_total: 5, agent_working: 0, agent_unseen: 1 }] });
assertEq("fallback 1 unseen on fresh bar", r.unseen, 1);

// 2 agents working while attached, 1 finishes while attached, detach while 1 still works -> 1 unseen.
root.sessionWorkingUntil = {};
root.sessionPeakWorking = {};
heldAgentCounts({ sessions: [{ name: "gamma", attached: 1, agent_total: 5, agent_working: 2, agent_unseen: 0 }] });
fakeNow += 1000;
heldAgentCounts({ sessions: [{ name: "gamma", attached: 1, agent_total: 5, agent_working: 1, agent_unseen: 0 }] });
fakeNow += 1000;
heldAgentCounts({ sessions: [{ name: "gamma", attached: 0, agent_total: 5, agent_working: 1, agent_unseen: 0 }] });
fakeNow += 10000;
r = heldAgentCounts({ sessions: [{ name: "gamma", attached: 0, agent_total: 5, agent_working: 0, agent_unseen: 1 }] });
assertEq("1 unseen when second finished while attached", r.unseen, 1);
`
	cmd := exec.Command("node", "-e", harness)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("node eval %s: %v\n%s", path, err, out)
	}
}

func extractJSFunctions(src string, names []string) string {
	var out strings.Builder
	for _, name := range names {
		sig := "function " + name + "("
		idx := strings.Index(src, sig)
		if idx < 0 {
			continue
		}
		brace := strings.IndexByte(src[idx:], '{')
		if brace < 0 {
			continue
		}
		depth := 0
		end := -1
		for i := idx + brace; i < len(src); i++ {
			if src[i] == '{' {
				depth++
			} else if src[i] == '}' {
				depth--
				if depth == 0 {
					end = i + 1
					break
				}
			}
		}
		if end > idx {
			out.WriteString(src[idx:end])
			out.WriteString("\n")
		}
	}
	return out.String()
}
