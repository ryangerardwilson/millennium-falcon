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
			if got != want {
				t.Fatalf("%s status = %q, want %q", f.rel, got, want)
			}
		})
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
