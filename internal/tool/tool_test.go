package tool

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/appdb"
)

func TestSnapshotReadsOnlyTheOwnedKeys(t *testing.T) {
	env := newEnv(t)

	out := env.mustRun("snapshot")

	if want := "grok: 3 settings, 0 bindings\nclaude: 4 settings, 0 bindings\ncodex: 1 settings, 4 bindings\nagy: 4 settings, 0 bindings\n"; out != want {
		t.Fatalf("snapshot printed %q, want %q", out, want)
	}
	got := strings.Split(strings.TrimSpace(env.mustRun("list")), "\n")
	want := []string{
		"grok\tsetting\tterminal_theme\ttrue",
		"grok\tsetting\ttheme\tterminal",
		"grok\tsetting\tvim_mode\ttrue",
		"claude\tsetting\tpermission_mode\tbypassPermissions",
		"claude\tsetting\tskip_permission_prompt\ttrue",
		"claude\tsetting\ttheme\tdark",
		"claude\tsetting\ttui\tfullscreen",
		"codex\tsetting\ttheme\tmono-dark",
		"codex\tbind\tglobal\topen_transcript\ttab,ctrl-i",
		"codex\tbind\tcomposer\tqueue\t",
		"codex\tbind\tpager\tclose_transcript\tspace,tab",
		"codex\tbind\tpager\tscroll_up\tup,k",
		"agy\tsetting\talt_screen_mode\talways",
		"agy\tsetting\tartifact_review_policy\talways-proceed",
		"agy\tsetting\tcolor_scheme\tterminal",
		"agy\tsetting\ttool_permission\talways-proceed",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("list:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	env.noDecoyInRecord()
	if _, err := os.Stat(filepath.Join(env.runtime, "tesseract-desktop")); !os.IsNotExist(err) {
		t.Fatalf("snapshot touched the desktop record: %v", err)
	}
	if calls := env.log("omarchy"); calls != nil {
		t.Fatalf("snapshot ran omarchy: %v", calls)
	}
}

func TestApplyAfterSnapshotKeepsEveryByte(t *testing.T) {
	env := newEnv(t)
	env.mustRun("snapshot")

	out := env.mustRun("apply")

	if want := "grok: up to date\nclaude: up to date\ncodex: up to date\nagy: up to date\n"; out != want {
		t.Fatalf("apply printed %q, want %q", out, want)
	}
	grokWant := replaceOnce(t, grokConfigFixture, "terminal_theme = true\n", "terminal_theme = true\nsidebar = false\n")
	for rel, want := range map[string]string{grokConfig: grokWant, claudeSettings: claudeSettingsFixture, claudeKeysPath: claudeKeysFixture, codexConfig: codexConfigFixture, agySettings: agySettingsFixture, agyKeysPath: agyKeysFixture} {
		if got := env.read(rel); got != want {
			t.Errorf("%s changed:\n%s", rel, got)
		}
	}
}

func TestSetGrokVimChangesOnlyThatLine(t *testing.T) {
	env := newEnv(t)

	out := env.mustRun("set", "grok", "vim", "off")

	if want := "grok: wrote " + env.path(grokConfig) + "\n"; out != want {
		t.Fatalf("set printed %q, want %q", out, want)
	}
	if got, want := env.read(grokConfig), replaceOnce(t, grokConfigFixture, "vim_mode = true\n", "vim_mode = false\n"); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
	if _, err := os.Stat(env.path(grokPager)); !os.IsNotExist(err) {
		t.Fatalf("set vim created pager.toml: %v", err)
	}
	if info, _ := os.Stat(env.path(grokConfig)); info.Mode().Perm() != 0o600 {
		t.Fatalf("config.toml mode is %v, want 0600", info.Mode().Perm())
	}
	env.noDecoyInRecord()
}

func TestSetGrokVimKeepsUnifiedChannelTable(t *testing.T) {
	env := newEnv(t)
	const unified = `[cli]
channel = "unified"
installer = "internal"

[ui]
vim_mode = true
max_thoughts_width = 120
theme = "terminal"

[features]
terminal_theme = true

[cli.channels.unified]
binary = "agent-host"
sources = [
    { url = "https://x.ai/cli/unified", auth = "anonymous" },
    { url = "https://storage.googleapis.com/grok-build-public-artifacts/cli/unified", auth = "anonymous" },
]
`
	env.write(grokConfig, unified)

	env.mustRun("set", "grok", "vim", "off")

	want := strings.Replace(unified, "vim_mode = true\n", "vim_mode = false\n", 1)
	if got := env.read(grokConfig); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
}

func TestSetGrokThemeKeepsTheLineComment(t *testing.T) {
	env := newEnv(t)

	env.mustRun("set", "grok", "theme", "tokyo")

	want := replaceOnce(t, grokConfigFixture, `theme = "terminal" # the TUI theme`, `theme = "tokyo" # the TUI theme`)
	if got := env.read(grokConfig); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
}

func TestSetGrokPromptBackgroundCreatesThePagerFile(t *testing.T) {
	env := newEnv(t)

	env.mustRun("set", "grok", "prompt-bg", "#101010")

	if got, want := env.read(grokPager), "[scrollback.blocks.prompt]\nbg = \"#101010\"\n"; got != want {
		t.Fatalf("pager.toml = %q, want %q", got, want)
	}
	if got := env.read(grokConfig); got != grokConfigFixture {
		t.Fatalf("config.toml changed:\n%s", got)
	}
}

func TestSetGrokPromptBackgroundKeepsTheRestOfThePagerFile(t *testing.T) {
	env := newEnv(t)
	pager := "[scrollback]\nwrap = true\n\n[scrollback.blocks.prompt]\nbg = \"none\"\nfg = \"red\"\n"
	env.write(grokPager, pager)

	env.mustRun("set", "grok", "prompt-bg", "#202020")

	if got, want := env.read(grokPager), replaceOnce(t, pager, `bg = "none"`, `bg = "#202020"`); got != want {
		t.Fatalf("pager.toml = %q, want %q", got, want)
	}
}

func TestSetClaudeThemeKeepsTheOtherKeysAndTheirOrder(t *testing.T) {
	env := newEnv(t)

	env.mustRun("set", "claude", "theme", "light")

	if got, want := env.read(claudeSettings), replaceOnce(t, claudeSettingsFixture, `"theme": "dark"`, `"theme": "light"`); got != want {
		t.Fatalf("settings.json:\n%s\nwant:\n%s", got, want)
	}
	if got := env.read(claudeKeysPath); got != claudeKeysFixture {
		t.Fatalf("keybindings.json changed:\n%s", got)
	}
}

func TestSetClaudeTUIAddsAMissingKeyAtTheEnd(t *testing.T) {
	env := newEnv(t)
	settings := replaceOnce(t, claudeSettingsFixture, "  \"tui\": \"fullscreen\",\n", "")
	env.write(claudeSettings, settings)

	env.mustRun("set", "claude", "tui", "default")

	want := replaceOnce(t, settings, "  \"skipDangerousModePermissionPrompt\": true\n}", "  \"skipDangerousModePermissionPrompt\": true,\n  \"tui\": \"default\"\n}")
	if got := env.read(claudeSettings); got != want {
		t.Fatalf("settings.json:\n%s\nwant:\n%s", got, want)
	}
}

func TestClaudeKeybindingsAreNotInTheRecord(t *testing.T) {
	env := newEnv(t)
	env.mustRun("snapshot", "claude")
	if err := os.Remove(env.path(claudeKeysPath)); err != nil {
		t.Fatal(err)
	}

	for _, argv := range [][]string{
		{"bind", "claude", "Global", "ctrl+t", "app:toggleTodos"},
		{"unbind", "claude", "Global", "ctrl+q"},
	} {
		code, _, errOut := env.run(argv...)
		if code == 0 || !strings.Contains(errOut, "claude/keybindings.json in the tesseract repo") {
			t.Fatalf("%v: code = %d, stderr = %q", argv, code, errOut)
		}
	}
	env.mustRun("apply", "claude")
	if _, err := os.Stat(env.path(claudeKeysPath)); !os.IsNotExist(err) {
		t.Fatalf("apply wrote keybindings.json: %v", err)
	}
	if got := env.mustRun("list"); strings.Contains(got, "claude\tbind") {
		t.Fatalf("the record holds claude bindings:\n%s", got)
	}
}

func TestAgyKeybindingsAreNotInTheRecord(t *testing.T) {
	env := newEnv(t)
	env.mustRun("snapshot", "agy")
	if err := os.Remove(env.path(agyKeysPath)); err != nil {
		t.Fatal(err)
	}

	for _, argv := range [][]string{
		{"bind", "agy", "Global", "ctrl+k", "navigation.half_page_up"},
		{"unbind", "agy", "Global", "ctrl+k"},
	} {
		code, _, errOut := env.run(argv...)
		if code == 0 || !strings.Contains(errOut, "agy/keybindings.json in the tesseract repo") {
			t.Fatalf("%v: code = %d, stderr = %q", argv, code, errOut)
		}
	}
	env.mustRun("apply", "agy")
	if _, err := os.Stat(env.path(agyKeysPath)); !os.IsNotExist(err) {
		t.Fatalf("apply wrote agy keybindings.json: %v", err)
	}
	if got := env.mustRun("list"); strings.Contains(got, "agy\tbind") {
		t.Fatalf("the record holds agy bindings:\n%s", got)
	}
}

func TestBindAndUnbindCodexTouchOnlyTheKeymapTables(t *testing.T) {
	env := newEnv(t)
	before := decoyLines(codexConfigFixture)

	env.mustRun("bind", "codex", "pager", "scroll_up", "up,k,ctrl-k")
	env.mustRun("bind", "codex", "pager", "page_down", "page-down")
	env.mustRun("unbind", "codex", "composer", "queue")

	want := replaceOnce(t, codexConfigFixture, "scroll_up = [\n  \"up\", # arrow\n  \"k\",\n]\n", "scroll_up = [\"up\", \"k\", \"ctrl-k\"]\npage_down = [\"page-down\"]\n")
	want = replaceOnce(t, want, "queue = []\n", "")
	got := env.read(codexConfig)
	if got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
	if after := decoyLines(got); !reflect.DeepEqual(after, before) {
		t.Fatalf("decoy lines moved from %v to %v", before, after)
	}
	env.noDecoyInRecord()
}

func TestSetCodexThemeLeavesTheMultilineStringAlone(t *testing.T) {
	env := newEnv(t)

	env.mustRun("set", "codex", "theme", "ansi")

	want := replaceOnce(t, codexConfigFixture, "theme = \"mono-dark\"\nmodel", "theme = \"ansi\"\nmodel")
	if got := env.read(codexConfig); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
}

func TestCodexKeymapTableIsAddedWhenMissing(t *testing.T) {
	env := newEnv(t)
	config := "theme = \"mono-dark\"\n\n[model_providers.ZAI]\nexperimental_bearer_token = \"decoy-token-0000\"\n"
	env.write(codexConfig, config)

	env.mustRun("bind", "codex", "global", "open_transcript", "tab")

	if got, want := env.read(codexConfig), config+"\n[tui.keymap.global]\nopen_transcript = [\"tab\"]\n"; got != want {
		t.Fatalf("config.toml = %q, want %q", got, want)
	}
}

func TestAMissingRequiredFileChangesNothing(t *testing.T) {
	env := newEnv(t)
	env.mustRun("snapshot")
	grok := replaceOnce(t, grokConfigFixture, "vim_mode = true", "vim_mode = false")
	env.write(grokConfig, grok)
	if err := os.Remove(env.path(claudeSettings)); err != nil {
		t.Fatal(err)
	}

	code, _, errOut := env.run("apply")

	if code == 0 || !strings.Contains(errOut, claudeSettings) {
		t.Fatalf("apply exited %d with %q, want a failure naming settings.json", code, errOut)
	}
	if got := env.read(grokConfig); got != grok {
		t.Fatalf("apply wrote grok config before failing:\n%s", got)
	}
	if _, err := os.Stat(env.path(claudeSettings)); !os.IsNotExist(err) {
		t.Fatalf("apply created settings.json: %v", err)
	}
}

func TestSetWithAMissingConfigWritesNoRow(t *testing.T) {
	env := newEnv(t)
	if err := os.Remove(env.path(codexConfig)); err != nil {
		t.Fatal(err)
	}

	code, _, errOut := env.run("set", "codex", "theme", "ansi")

	if code == 0 || !strings.Contains(errOut, codexConfig) {
		t.Fatalf("set exited %d with %q, want a failure naming config.toml", code, errOut)
	}
	if out := env.mustRun("list"); out != "" {
		t.Fatalf("the record holds rows after a failed set:\n%s", out)
	}
	if _, err := os.Stat(env.path(codexConfig)); !os.IsNotExist(err) {
		t.Fatalf("set created config.toml: %v", err)
	}
}

func TestApplyOfANamedToolWithNoRecordFails(t *testing.T) {
	env := newEnv(t)

	code, _, errOut := env.run("apply", "codex")

	if code == 0 || !strings.Contains(errOut, "tesseract tool snapshot codex") {
		t.Fatalf("apply exited %d with %q", code, errOut)
	}
	if got := env.read(codexConfig); got != codexConfigFixture {
		t.Fatalf("config.toml changed:\n%s", got)
	}
}

func TestAFailedPutKeepsTheWrite(t *testing.T) {
	env := newEnv(t)
	env.write("../stub/s3-put-error", "bucket is read-only")

	code, _, errOut := env.run("set", "grok", "theme", "tokyo")

	if code != 0 {
		t.Fatalf("set exited %d: %s", code, errOut)
	}
	if !strings.Contains(errOut, "s3 put s3://backups/tesseract-tools.sqlite") {
		t.Fatalf("stderr does not name the failed put: %q", errOut)
	}
	if out := env.mustRun("list"); !strings.Contains(out, "grok\tsetting\ttheme\ttokyo") {
		t.Fatalf("the row is gone after a failed put:\n%s", out)
	}
}

func TestAnEmptyRecordIsNotPublished(t *testing.T) {
	env := newEnv(t)

	if out := env.mustRun("list"); out != "" {
		t.Fatalf("list printed %q", out)
	}
	for _, call := range env.log("s3") {
		if strings.HasPrefix(call, "put") {
			t.Fatalf("an empty record was put: %v", env.log("s3"))
		}
	}
}

func TestAWritePublishesTheRecord(t *testing.T) {
	env := newEnv(t)

	env.mustRun("set", "codex", "theme", "ansi")

	if _, err := os.Stat(filepath.Join(env.stub, "s3", "tesseract-tools.sqlite")); err != nil {
		t.Fatalf("the record was not published: %v", err)
	}
	env.noDecoyInRecord()
}

func TestSQLXRootSkipsS3(t *testing.T) {
	env := newEnv(t)
	root := filepath.Join(t.TempDir(), "sqlx")
	t.Setenv("SQLX_ROOT", root)

	env.mustRun("set", "grok", "vim", "off")

	if _, err := os.Stat(filepath.Join(root, "data", "tesseract-tools.sqlite")); err != nil {
		t.Fatalf("the record is not under SQLX_ROOT: %v", err)
	}
	if calls := env.log("s3"); calls != nil {
		t.Fatalf("s3 was called under SQLX_ROOT: %v", calls)
	}
}

func TestRejectedShapes(t *testing.T) {
	env := newEnv(t)
	for _, argv := range [][]string{
		{},
		{"list", "grok"},
		{"snapshot", "omarchy"},
		{"set", "grok", "vim", "maybe"},
		{"set", "grok", "tui", "x"},
		{"set", "codex", "vim", "on"},
		{"bind", "grok", "Global", "ctrl+q", "app:exit"},
		{"bind", "codex", "editor", "quit", "q"},
		{"bind", "codex", "pager", "quit", "q,,x"},
		{"unbind", "codex", "pager", "nothing_bound"},
	} {
		if code, _, _ := env.run(argv...); code == 0 {
			t.Errorf("%v exited 0", argv)
		}
	}
	if got := env.read(codexConfig); got != codexConfigFixture {
		t.Fatalf("a rejected command wrote config.toml:\n%s", got)
	}
}

func TestOpenDeletesClaudeBindingRowsLeftInTheRecord(t *testing.T) {
	env := newEnv(t)
	env.mustRun("snapshot", "codex")
	path := appdb.File(databaseName)
	if err := appdb.Exec(path, `INSERT INTO tool_binding (tool, scope, key, value) VALUES ('claude', 'Global', 'ctrl+q', '"app:exit"')`); err != nil {
		t.Fatal(err)
	}

	env.mustRun("list")

	var rows []struct {
		N int `json:"n"`
	}
	if err := appdb.QueryJSON(path, "SELECT COUNT(*) AS n FROM tool_binding WHERE tool = 'claude'", &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].N != 0 {
		t.Fatalf("claude binding rows remain: %v", rows)
	}
}

func TestMissingAntigravityFileIsSkippedWhenNoToolIsNamed(t *testing.T) {
	env := newEnv(t)
	if err := os.Remove(env.path(agySettings)); err != nil {
		t.Fatal(err)
	}

	code, out, errOut := env.run("snapshot")
	if code != 0 {
		t.Fatalf("snapshot exited %d: %s", code, errOut)
	}
	if !strings.Contains(out, "grok: 3 settings") || strings.Contains(out, "agy:") {
		t.Fatalf("snapshot printed %q", out)
	}
	if !strings.Contains(errOut, "agy: settings file missing; skipped") {
		t.Fatalf("stderr %q", errOut)
	}
	if strings.Contains(env.mustRun("list"), "agy\t") {
		t.Fatal("a missing Antigravity file was recorded")
	}
}

func TestSetAntigravityColorSchemeKeepsTheOtherKeys(t *testing.T) {
	env := newEnv(t)
	drifted := replaceOnce(t, agySettingsFixture, `"colorScheme": "terminal"`, `"colorScheme": "dark"`)
	env.write(agySettings, drifted)

	env.mustRun("set", "agy", "color-scheme", "terminal")

	if got, want := env.read(agySettings), agySettingsFixture; got != want {
		t.Fatalf("settings.json:\n%s\nwant:\n%s", got, want)
	}
}

func TestSetClaudePermissionModeKeepsTheAllowList(t *testing.T) {
	env := newEnv(t)
	drifted := replaceOnce(t, claudeSettingsFixture, `"defaultMode": "bypassPermissions"`, `"defaultMode": "default"`)
	env.write(claudeSettings, drifted)

	env.mustRun("set", "claude", "permission-mode", "bypassPermissions")

	got := env.read(claudeSettings)
	if got != claudeSettingsFixture {
		t.Fatalf("settings.json:\n%s\nwant:\n%s", got, claudeSettingsFixture)
	}
	if !strings.Contains(got, `"allow": ["Bash(ls:*)"]`) {
		t.Fatalf("allow list changed:\n%s", got)
	}
}

func TestOpenWidensAnOlderToolCheck(t *testing.T) {
	env := newEnv(t)
	path := filepath.Join(env.runtime, "tesseract-tools", "tesseract-tools.sqlite")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := appdb.Exec(path, `CREATE TABLE tool_setting (
  id INTEGER PRIMARY KEY,
  tool TEXT NOT NULL,
  name TEXT NOT NULL,
  value TEXT NOT NULL,
  CHECK (tool in ('grok', 'claude', 'codex'))
)`); err != nil {
		t.Fatal(err)
	}
	if err := appdb.Exec(path, `CREATE UNIQUE INDEX tool_setting_name ON tool_setting(tool, name)`); err != nil {
		t.Fatal(err)
	}
	if err := appdb.Exec(path, `INSERT INTO tool_setting (tool, name, value) VALUES ('grok', 'theme', 'terminal')`); err != nil {
		t.Fatal(err)
	}

	env.mustRun("snapshot", "agy")

	var rows []struct {
		SQL string `json:"sql"`
	}
	if err := appdb.QueryJSON(path, "SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'tool_setting'", &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || !strings.Contains(rows[0].SQL, "'agy'") {
		t.Fatalf("tool check was not widened: %v", rows)
	}
	if !strings.Contains(env.mustRun("list"), "grok\tsetting\ttheme\tterminal") {
		t.Fatal("widening the tool check dropped the Grok theme")
	}
}

func TestSnapshotSkipsAMissingGrokMemoryKey(t *testing.T) {
	env := newEnv(t)

	env.mustRun("snapshot", "grok")

	if strings.Contains(env.mustRun("list"), "grok\tsetting\tmemory\t") {
		t.Fatal("snapshot recorded a Grok memory row for a missing key")
	}
}

func TestSnapshotReadsGrokMemoryAndLeavesOtherMemoryKeys(t *testing.T) {
	env := newEnv(t)
	config := grokConfigFixture + "\n[memory]\nenabled = false\n\n[memory_v2]\nenabled = true\nbatch_dream_enabled = true\n"
	env.write(grokConfig, config)

	out := env.mustRun("snapshot", "grok")

	if want := "grok: 4 settings, 0 bindings\n"; out != want {
		t.Fatalf("snapshot printed %q, want %q", out, want)
	}
	got := env.mustRun("list")
	if !strings.Contains(got, "grok\tsetting\tmemory\ttrue") {
		t.Fatalf("list missing Grok memory:\n%s", got)
	}
	if strings.Contains(got, "batch_dream") || strings.Contains(got, "enabled = false") {
		t.Fatalf("list copied an unowned memory key:\n%s", got)
	}
}

func TestSetGrokMemoryCreatesTheMissingTable(t *testing.T) {
	env := newEnv(t)

	env.mustRun("set", "grok", "memory", "on")

	want := grokConfigFixture + "\n[memory_v2]\nenabled = true\n"
	if got := env.read(grokConfig); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
	if !strings.Contains(env.mustRun("list"), "grok\tsetting\tmemory\ttrue") {
		t.Fatal("set memory on did not record the row")
	}
}

func TestSetGrokMemoryOffChangesOnlyThatLine(t *testing.T) {
	env := newEnv(t)
	config := grokConfigFixture + "\n[memory_v2]\nenabled = true\n"
	env.write(grokConfig, config)

	env.mustRun("set", "grok", "memory", "off")

	want := replaceOnce(t, config, "enabled = true\n", "enabled = false\n")
	if got := env.read(grokConfig); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
}

func TestApplyGrokMemoryLeavesTheOlderMemoryKey(t *testing.T) {
	env := newEnv(t)
	config := grokConfigFixture + "\n[memory]\nenabled = false\n"
	env.write(grokConfig, config)

	env.mustRun("set", "grok", "memory", "on")

	want := config + "\n[memory_v2]\nenabled = true\n"
	if got := env.read(grokConfig); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
}

func TestSnapshotSkipsAMissingGrokSidebarKey(t *testing.T) {
	env := newEnv(t)

	env.mustRun("snapshot", "grok")

	if strings.Contains(env.mustRun("list"), "grok\tsetting\tsidebar\t") {
		t.Fatal("snapshot recorded a Grok sidebar row for a missing key")
	}
}

func TestApplyGrokWritesAMissingSidebarOff(t *testing.T) {
	env := newEnv(t)
	env.mustRun("snapshot", "grok")

	env.mustRun("apply", "grok")

	want := replaceOnce(t, grokConfigFixture, "terminal_theme = true\n", "terminal_theme = true\nsidebar = false\n")
	if got := env.read(grokConfig); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
}

func TestApplyGrokLeavesAPresentSidebarKey(t *testing.T) {
	env := newEnv(t)
	config := replaceOnce(t, grokConfigFixture, "terminal_theme = true\n", "terminal_theme = true\nsidebar = true\n")
	env.write(grokConfig, config)
	env.mustRun("snapshot", "grok")

	env.mustRun("apply", "grok")

	if got := env.read(grokConfig); got != config {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, config)
	}
}

func TestSetGrokSidebarOffChangesOnlyThatLine(t *testing.T) {
	env := newEnv(t)
	config := replaceOnce(t, grokConfigFixture, "terminal_theme = true\n", "terminal_theme = true\nsidebar = true\n")
	env.write(grokConfig, config)

	env.mustRun("set", "grok", "sidebar", "off")

	want := replaceOnce(t, config, "sidebar = true\n", "sidebar = false\n")
	if got := env.read(grokConfig); got != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
	if !strings.Contains(env.mustRun("list"), "grok\tsetting\tsidebar\tfalse") {
		t.Fatal("set sidebar off did not record the row")
	}
}
