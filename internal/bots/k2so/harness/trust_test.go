package harness

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Grok refuses to start until the worktree is in its trust store, and the
// sandbox cannot create that file. The launcher records it first.
func TestLaunchTrustsTheGrokWorktree(t *testing.T) {
	needLandlock(t)
	w := newWorld(t)
	w.broker.Config.Agents["grok"] = agentConfig{Binary: "/bin/true"}
	var out, errb bytes.Buffer
	l := Launcher{Broker: w.broker, Dir: w.repo, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb}
	if code := l.Launch("grok", nil); code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out.String(), errb.String())
	}
	path := filepath.Join(w.home, ".grok", "trusted_folders.toml")
	body := readFile(t, path)
	var folder string
	n := 0
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "[folders.") && strings.Contains(line, "/worktree") {
			n++
			folder = strings.TrimSuffix(strings.TrimPrefix(line, `[folders."`), `"]`)
		}
	}
	if n != 1 || !strings.HasPrefix(folder, w.broker.Root+"/") || !strings.Contains(body, "trusted = true") {
		t.Fatalf("trust file:\n%s", body)
	}
	if err := trustGrokFolder(w.home, folder); err != nil {
		t.Fatal(err)
	}
	if readFile(t, path) != body {
		t.Fatal("recording the same folder rewrote the trust file")
	}
}

// A browser login creates auth.json.lock and auth.json, neither there at
// launch, and replaces auth.json with a rename. The locked settings and
// skills beside them stay as they were, the session cannot unshare or
// remount its way to them, and the operator's copy stays writable.
func TestGrokLoginCanSaveTheCredential(t *testing.T) {
	needLandlock(t)
	w := newWorld(t)
	grok := filepath.Join(w.home, ".grok")
	config := filepath.Join(grok, "config.toml")
	skills := filepath.Join(grok, "skills")
	writeFile(t, config, "locked = true\n")
	writeFile(t, filepath.Join(skills, "keep.txt"), "keep\n")
	s := w.sessionOf("grok")
	auth := filepath.Join(grok, "auth.json")
	script := "set -u\n" +
		"printf 'lock\\n' > " + auth + ".lock || exit 1\n" +
		"printf 'first\\n' > " + auth + " || exit 2\n" +
		"printf 'saved\\n' > " + grok + "/.auth.tmp && mv " + grok + "/.auth.tmp " + auth + " || exit 3\n" +
		"printf 'x\\n' > " + config + " && exit 4\n" +
		"printf 'x\\n' > " + filepath.Join(skills, "new.txt") + " && exit 5\n" +
		"mv " + skills + " " + skills + ".old && exit 6\n" +
		"unshare --mount true && exit 7\n" +
		"mount -o remount,bind,rw " + config + " && exit 8\n" +
		"printf 'x\\n' > " + config + " && exit 9\n" +
		"exit 0\n"
	out, code := w.inside(s, s.Worktree, "/bin/sh", "-c", script)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if readFile(t, auth) != "saved\n" || readFile(t, auth+".lock") != "lock\n" {
		t.Fatalf("auth %q lock %q", readFile(t, auth), readFile(t, auth+".lock"))
	}
	if readFile(t, config) != "locked = true\n" || readFile(t, filepath.Join(skills, "keep.txt")) != "keep\n" {
		t.Fatal("a locked file changed")
	}
	if _, err := os.Stat(filepath.Join(skills, "new.txt")); !os.IsNotExist(err) {
		t.Fatal("a file was created under the locked skills directory")
	}
	operatorCanWrite(t, config)
}

// operatorCanWrite checks, outside every sandbox, that path opens for
// writing and that no sandbox mount reached this mount namespace.
func operatorCanWrite(t *testing.T, path string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatalf("the operator cannot write %s: %v", path, err)
	}
	f.Close()
	if strings.Contains(readFile(t, "/proc/self/mountinfo"), path) {
		t.Fatalf("a read-only mount of %s reached the operator", path)
	}
}

func TestTrustClaudeFolderPreservesExistingAndRespectsConfigDir(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(t.TempDir(), "wt")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	cj := filepath.Join(home, ".claude.json")
	writeFile(t, cj, `{"hasCompletedOnboarding":true,"projects":{"/keep":{"hasTrustDialogAccepted":true,"lastCost":1.5}}}`+"\n")
	if err := trustClaudeFolder(home, "", folder); err != nil {
		t.Fatal(err)
	}
	first := readFile(t, cj)
	var doc map[string]any
	if err := json.Unmarshal([]byte(first), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["hasCompletedOnboarding"] != true {
		t.Fatalf("top-level key lost: %s", first)
	}
	projects := doc["projects"].(map[string]any)
	if projects[folder].(map[string]any)["hasTrustDialogAccepted"] != true {
		t.Fatalf("folder not trusted: %s", first)
	}
	if projects["/keep"].(map[string]any)["lastCost"] != 1.5 {
		t.Fatalf("existing project lost: %s", first)
	}
	if err := trustClaudeFolder(home, "", folder); err != nil {
		t.Fatal(err)
	}
	if readFile(t, cj) != first {
		t.Fatal("idempotent trustClaudeFolder rewrote file")
	}

	cfgDir := filepath.Join(t.TempDir(), "claude-acct")
	if err := trustClaudeFolder(home, cfgDir, folder); err != nil {
		t.Fatal(err)
	}
	acctBody := readFile(t, filepath.Join(cfgDir, ".claude.json"))
	if !strings.Contains(acctBody, `"hasTrustDialogAccepted": true`) {
		t.Fatalf("CLAUDE_CONFIG_DIR trust missing: %s", acctBody)
	}
}

func TestCodexAndAgyAgentTrustArgs(t *testing.T) {
	home := t.TempDir()
	wt := filepath.Join(t.TempDir(), "wt")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	codexProfile := Profile{Name: "codex", Binary: "/usr/local/bin/codex"}
	got := agentTrustArgs(codexProfile, home, []string{wt}, []string{"fork", "x-1"})
	if len(got) < 4 || got[0] != "-c" || !strings.Contains(got[1], `trust_level="trusted"`) || !strings.Contains(got[1], wt) || !slices.Equal(got[len(got)-2:], []string{"fork", "x-1"}) {
		t.Fatalf("codex agentTrustArgs = %q", got)
	}
	shOverride := Profile{Name: "codex", Binary: "/bin/sh"}
	if kept := agentTrustArgs(shOverride, home, []string{wt}, []string{"-c", "echo hi"}); !slices.Equal(kept, []string{"-c", "echo hi"}) {
		t.Fatalf("non-codex binary override got trust flags: %q", kept)
	}
}

func TestLaunchTrustsClaudeAndCodexWorktrees(t *testing.T) {
	needLandlock(t)
	w := newWorld(t)
	claudeBin := filepath.Join(t.TempDir(), "claude")
	writeFile(t, claudeBin, "#!/bin/sh\necho claude-ok\n")
	if err := os.Chmod(claudeBin, 0o755); err != nil {
		t.Fatal(err)
	}
	w.broker.Config.Agents["claude"] = agentConfig{Binary: claudeBin}
	var out, errb bytes.Buffer
	l := Launcher{Broker: w.broker, Dir: w.repo, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb}
	if code := l.Launch("claude", nil); code != 0 {
		t.Fatalf("claude launch %d: %s %s", code, out.String(), errb.String())
	}
	cj := readFile(t, filepath.Join(w.home, ".claude.json"))
	if !strings.Contains(cj, `"hasTrustDialogAccepted": true`) || !strings.Contains(cj, "/worktree") {
		t.Fatalf("claude worktree not trusted in .claude.json: %s", cj)
	}

	codexBin := filepath.Join(t.TempDir(), "codex")
	writeFile(t, codexBin, "#!/bin/sh\necho \"args=$*\"\n")
	if err := os.Chmod(codexBin, 0o755); err != nil {
		t.Fatal(err)
	}
	w.broker.Config.Agents["codex"] = agentConfig{Binary: codexBin}
	out.Reset()
	errb.Reset()
	if code := l.Launch("codex", nil); code != 0 {
		t.Fatalf("codex launch %d: %s %s", code, out.String(), errb.String())
	}
	if !strings.Contains(out.String(), `trust_level="trusted"`) || !strings.Contains(out.String(), "/worktree") {
		t.Fatalf("codex launch missing trust override: %s", out.String())
	}
}

func TestTrustAgyFolderPreservesSettingsAndIsIdempotent(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(t.TempDir(), "wt")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(agyStateDir(home), "settings.json")
	writeFile(t, settingsPath, `{"altScreenMode":"always","trustedWorkspaces":["/keep"]}`+"\n")

	if err := trustAgyFolder(home, folder); err != nil {
		t.Fatal(err)
	}
	first := readFile(t, settingsPath)
	var doc map[string]any
	if err := json.Unmarshal([]byte(first), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["altScreenMode"] != "always" {
		t.Fatalf("existing key lost: %s", first)
	}
	rawList, _ := doc["trustedWorkspaces"].([]any)
	var list []string
	for _, item := range rawList {
		if s, ok := item.(string); ok {
			list = append(list, s)
		}
	}
	if !slices.Equal(list, []string{"/keep", folder}) {
		t.Fatalf("trustedWorkspaces = %q, want [/keep %s]", list, folder)
	}
	if err := trustAgyFolder(home, folder); err != nil {
		t.Fatal(err)
	}
	if readFile(t, settingsPath) != first {
		t.Fatal("idempotent trustAgyFolder rewrote settings.json")
	}
}
