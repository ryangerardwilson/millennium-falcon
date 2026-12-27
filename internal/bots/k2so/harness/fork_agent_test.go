package harness

import (
	"bufio"
	"bytes"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type memKeyring struct {
	items map[string][]byte
}

func (m *memKeyring) Get(service, user string) ([]byte, bool, error) {
	v, ok := m.items[service+"\x00"+user]
	return v, ok, nil
}

func (m *memKeyring) Set(service, user string, secret []byte) error {
	if m.items == nil {
		m.items = map[string][]byte{}
	}
	m.items[service+"\x00"+user] = append([]byte(nil), secret...)
	return nil
}

func writeAgyDB(t *testing.T, home, id, workspace, parent, modified string) {
	t.Helper()
	root := agyStateDir(home)
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(root, "conversation_summaries.db")
	sql := `CREATE TABLE IF NOT EXISTS conversation_summaries (
		conversation_id TEXT PRIMARY KEY,
		workspace_uris TEXT NOT NULL,
		last_modified_time TEXT NOT NULL,
		parent_conversation_id TEXT NOT NULL DEFAULT ''
	);
	INSERT OR REPLACE INTO conversation_summaries(conversation_id, workspace_uris, last_modified_time, parent_conversation_id)
	VALUES (` + q(id) + `, ` + q(`["file://`+workspace+`"]`) + `, ` + q(modified) + `, ` + q(parent) + `);`
	cmd := exec.Command("sqlite3", db, sql)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sqlite3 %v: %s", err, out)
	}
}

func writeAgyTranscript(t *testing.T, home, id, name, body string) {
	t.Helper()
	path := filepath.Join(agyStateDir(home), "brain", id, ".system_generated", "logs", name)
	writeFile(t, path, body)
}

func dbusCallFrame(serial uint32, dest, path, iface, member, sig string, body []byte) []byte {
	var fields dbusWriter
	fields.headerStr(1, path)
	fields.headerStr(2, iface)
	fields.headerStr(3, member)
	fields.headerStr(6, dest)
	if sig != "" {
		fields.headerSig(8, sig)
	}
	return encodeDBusFrame(1, serial, fields.buf, body)
}

func dialKeyringTestClient(t *testing.T, sock string) (net.Conn, *bufio.Reader) {
	t.Helper()
	conn, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	br := bufio.NewReader(conn)
	if _, err := conn.Write([]byte("\x00AUTH\r\n")); err != nil {
		t.Fatal(err)
	}
	if line, err := br.ReadString('\n'); err != nil || !strings.HasPrefix(line, "REJECTED") {
		t.Fatalf("AUTH reply %q %v", line, err)
	}
	if _, err := conn.Write([]byte("AUTH EXTERNAL 30\r\n")); err != nil {
		t.Fatal(err)
	}
	if line, err := br.ReadString('\n'); err != nil || !strings.HasPrefix(line, "OK ") {
		t.Fatalf("AUTH EXTERNAL reply %q %v", line, err)
	}
	if _, err := conn.Write([]byte("NEGOTIATE_UNIX_FD\r\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := br.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("BEGIN\r\n")); err != nil {
		t.Fatal(err)
	}
	return conn, br
}

func encodeStringMap(m map[string]string) []byte {
	var entries dbusWriter
	for k, v := range m {
		entries.align(8)
		entries.str(k)
		entries.str(v)
	}
	var out dbusWriter
	out.u32(uint32(len(entries.buf)))
	out.align(8)
	out.buf = append(out.buf, entries.buf...)
	return out.buf
}

func writeStringMap(w *dbusWriter, m map[string]string) {
	lenPos := len(w.buf)
	w.u32(0)
	lenPos = len(w.buf) - 4
	w.align(8)
	start := len(w.buf)
	for k, v := range m {
		w.align(8)
		w.str(k)
		w.str(v)
	}
	n := uint32(len(w.buf) - start)
	w.buf[lenPos] = byte(n)
	w.buf[lenPos+1] = byte(n >> 8)
	w.buf[lenPos+2] = byte(n >> 16)
	w.buf[lenPos+3] = byte(n >> 24)
}

func encodeCreateItemBody(attrs map[string]string, secret []byte) []byte {
	var body dbusWriter
	body.u32(0)
	body.align(8)
	start := len(body.buf)
	body.align(8)
	body.str("org.freedesktop.Secret.Item.Label")
	body.sig("s")
	body.str("antigravity")
	body.align(8)
	body.str("org.freedesktop.Secret.Item.Attributes")
	body.sig("a{ss}")
	writeStringMap(&body, attrs)
	n := uint32(len(body.buf) - start)
	body.buf[0] = byte(n)
	body.buf[1] = byte(n >> 8)
	body.buf[2] = byte(n >> 16)
	body.buf[3] = byte(n >> 24)
	body.align(8)
	body.str(secretSessionPath)
	body.byteArray(nil)
	body.byteArray(secret)
	body.str("text/plain")
	body.u32(1)
	return body.buf
}

func mustDBusReply(t *testing.T, conn net.Conn, br *bufio.Reader, frame []byte, wantType uint8, label string) dbusMsg {
	t.Helper()
	if _, err := conn.Write(frame); err != nil {
		t.Fatalf("%s write: %v", label, err)
	}
	reply, err := readDBusMsg(br)
	if err != nil || reply.msgType != wantType {
		t.Fatalf("%s: got type=%d err=%v, want %d", label, reply.msgType, err, wantType)
	}
	return reply
}

func TestKeyringProxyScopesToAntigravityOnly(t *testing.T) {
	backend := &memKeyring{items: map[string][]byte{
		agyKeyringService + "\x00" + agyKeyringUser: []byte("dummy-oauth-payload"),
		"chrome\x00operator":                        []byte("other-secret"),
	}}
	sock := filepath.Join(t.TempDir(), "keyring.sock")
	l, err := startKeyringProxy(sock, backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })

	conn, br := dialKeyringTestClient(t, sock)

	mustDBusReply(t, conn, br, dbusCallFrame(1, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "Hello", "", nil), 2, "Hello")

	reply := mustDBusReply(t, conn, br, dbusCallFrame(2, "org.freedesktop.secrets", secretCollectionPath, "org.freedesktop.Secret.Collection", "SearchItems", "a{ss}", encodeStringMap(map[string]string{"service": "gemini", "username": "antigravity"})), 2, "SearchItems(agy)")
	dr := &dbusReader{buf: reply.body}
	if items, ok := dr.stringArray(); !ok || !slices.Equal(items, []string{secretItemPath}) {
		t.Fatalf("SearchItems(agy) items = %v", items)
	}

	var gsBody dbusWriter
	gsBody.str(secretSessionPath)
	reply = mustDBusReply(t, conn, br, dbusCallFrame(3, "org.freedesktop.secrets", secretItemPath, "org.freedesktop.Secret.Item", "GetSecret", "o", gsBody.buf), 2, "GetSecret")
	if !bytes.Contains(reply.body, []byte("dummy-oauth-payload")) {
		t.Fatalf("GetSecret missing payload")
	}

	mustDBusReply(t, conn, br, dbusCallFrame(4, "org.freedesktop.secrets", secretCollectionPath, "org.freedesktop.Secret.Collection", "CreateItem", "a{sv}(oayays)b", encodeCreateItemBody(map[string]string{"service": "gemini", "username": "antigravity"}, []byte("refreshed-payload"))), 2, "CreateItem(agy)")
	if got := string(backend.items[agyKeyringService+"\x00"+agyKeyringUser]); got != "refreshed-payload" {
		t.Fatalf("backend updated = %q", got)
	}

	mustDBusReply(t, conn, br, dbusCallFrame(5, "org.freedesktop.secrets", secretCollectionPath, "org.freedesktop.Secret.Collection", "SearchItems", "a{ss}", encodeStringMap(map[string]string{"service": "chrome", "username": "operator"})), 3, "SearchItems(chrome)")
	mustDBusReply(t, conn, br, dbusCallFrame(6, "org.freedesktop.secrets", secretCollectionPath, "org.freedesktop.Secret.Collection", "CreateItem", "a{sv}(oayays)b", encodeCreateItemBody(map[string]string{"service": "ssh", "username": "id"}, []byte("x"))), 3, "CreateItem(ssh)")
	mustDBusReply(t, conn, br, dbusCallFrame(7, "org.freedesktop.secrets", secretItemPath, "org.freedesktop.Secret.Item", "Delete", "", nil), 3, "Delete")
	mustDBusReply(t, conn, br, dbusCallFrame(8, "org.freedesktop.systemd1", "/org/freedesktop/systemd1", "org.freedesktop.systemd1.Manager", "StartUnit", "", nil), 3, "systemd1")
}

func TestAgyConfinedSessionGetsScopedKeyringAndHidesHostBus(t *testing.T) {
	needLandlock(t)
	w := newWorld(t)
	w.broker.Keyring = &memKeyring{items: map[string][]byte{
		agyKeyringService + "\x00" + agyKeyringUser: []byte("dummy-agy-token"),
	}}
	hostBus := filepath.Join(w.run, "bus")
	listenAt(t, hostBus)
	p, ok := w.broker.Config.Profile("agy", w.home)
	if !ok {
		t.Fatal("agy profile missing")
	}
	s, err := w.broker.open(openSpec{Profile: p, Repo: w.repo})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.broker.listen(s); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.broker.stop(s) })
	if s.KeyringSocket == "" {
		t.Fatal("agy Session has no KeyringSocket")
	}
	if out, code := w.inside(s, s.Worktree, w.broker.Self, "dial", hostBus); code == 0 {
		t.Fatalf("agy Session reached host bus: %s", out)
	}
	if out, code := w.inside(s, s.Worktree, w.broker.Self, "dial", s.KeyringSocket); code != 0 {
		t.Fatalf("agy Session could not reach keyring proxy: %s", out)
	}
	out, code := w.inside(s, s.Worktree, "env")
	if code != 0 || !strings.Contains(out, "DBUS_SESSION_BUS_ADDRESS=unix:path="+s.KeyringSocket) {
		t.Fatalf("agy env missing keyring proxy: %d %s", code, out)
	}
}

func TestForkStillRefusesAgy(t *testing.T) {
	w := newWorld(t)
	src := forkPeer(t, w, "agy", 1)
	writeAgyDB(t, w.home, "agy-1", src.Worktree, "", "2026-12-22 01:00:00+00:00")
	writeAgyTranscript(t, w.home, "agy-1", "transcript.jsonl", `{"type":"USER_INPUT","content":"hello"}`+"\n")
	if _, err := w.broker.forkSource("abc", 1); err == nil || !strings.Contains(err.Error(), "not claude, codex, or grok") {
		t.Fatalf("fork allowed agy: %v", err)
	}
}

func TestForkSameAgentUsesNativeForkAndAgyUsesHandoff(t *testing.T) {
	w := newWorld(t)

	cSrc := forkPeer(t, w, "claude", 1)
	cProj := claudeProject(filepath.Join(w.home, ".claude"), cSrc.Worktree)
	writeFile(t, filepath.Join(cProj, "c-1.jsonl"), `{"type":"user","message":{"content":"fix bug"}}`+"\n")
	got, err := w.broker.forkTargetSource("abc", 1, "claude")
	if err != nil || got.agent != "claude" || !slices.Equal(got.args, []string{"--resume", "c-1", "--fork-session"}) || got.prepare == nil {
		t.Fatalf("claude->claude: %+v %v", got, err)
	}

	xSrc := forkPeer(t, w, "codex", 2)
	writeFile(t, filepath.Join(w.home, ".codex", "sessions", "2026", "12", "22", "rollout-1.jsonl"),
		`{"type":"session_meta","payload":{"id":"x-1","cwd":"`+xSrc.Worktree+`"}}`+"\n")
	got, err = w.broker.forkTargetSource("abc", 2, "codex")
	if err != nil || got.agent != "codex" || !slices.Equal(got.args, []string{"fork", "x-1"}) {
		t.Fatalf("codex->codex: %+v %v", got, err)
	}

	gSrc := forkPeer(t, w, "grok", 3)
	writeFile(t, filepath.Join(w.home, ".grok", "sessions", "ws", "g-1", "summary.json"),
		`{"info":{"id":"g-1","cwd":"`+gSrc.Worktree+`"},"updated_at":"2026-12-22T01:00:00Z"}`)
	got, err = w.broker.forkTargetSource("abc", 3, "grok")
	if err != nil || got.agent != "grok" || !slices.Equal(got.args, []string{"--resume", "g-1", "--fork-session"}) {
		t.Fatalf("grok->grok: %+v %v", got, err)
	}

	aSrc := forkPeer(t, w, "agy", 4)
	writeAgyDB(t, w.home, "sub-1", aSrc.Worktree, "agy-1", "2026-12-22 02:00:00+00:00")
	writeAgyDB(t, w.home, "agy-1", aSrc.Worktree, "", "2026-12-22 01:00:00+00:00")
	writeAgyTranscript(t, w.home, "agy-1", "transcript_full.jsonl",
		`{"type":"USER_INPUT","content":"ship the feature"}`+"\n"+
			`{"type":"PLANNER_RESPONSE","thinking":"hidden thoughts","tool_calls":[{"name":"run"}],"content":"I updated the parser."}`+"\n"+
			`{"type":"GENERIC","content":"secret tool stdout"}`+"\n")
	got, err = w.broker.forkTargetSource("abc", 4, "agy")
	if err != nil || got.agent != "agy" || len(got.args) != 2 || got.args[0] != "--prompt-interactive" {
		t.Fatalf("agy->agy: %+v %v", got, err)
	}
	assertHandoff(t, got.args[1], []string{"ship the feature", "I updated the parser."}, []string{"--conversation", "--resume", "agy-1", "hidden thoughts", "secret tool stdout"})
}

func assertHandoff(t *testing.T, prompt string, want, forbid []string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(prompt, w) {
			t.Fatalf("handoff missing %q: %s", w, prompt)
		}
	}
	for _, f := range forbid {
		if strings.Contains(prompt, f) {
			t.Fatalf("handoff leaked %q: %s", f, prompt)
		}
	}
}

func TestForkCrossAgentClaudeAndCodex(t *testing.T) {
	w := newWorld(t)
	fakePat := "ghp_" + strings.Repeat("A", 36)
	fakeBearer := "Bearer " + strings.Repeat("b", 24)
	fakeAssign := "DEMO_API_KEY=" + strings.Repeat("c", 16)

	cSrc := forkPeer(t, w, "claude", 1)
	cProj := claudeProject(filepath.Join(w.home, ".claude"), cSrc.Worktree)
	writeFile(t, filepath.Join(cProj, "claude-id-99.jsonl"), strings.Join([]string{
		`{"type":"user","message":{"content":[{"type":"text","text":"Check auth with ` + fakePat + `"},{"type":"tool_result","text":"raw tool secret"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"thinking","text":"internal"},{"type":"text","text":"Checked it with ` + fakeBearer + `"}]}}`,
	}, "\n")+"\n")
	got, err := w.broker.forkTargetSource("abc", 1, "agy")
	if err != nil || got.agent != "agy" || len(got.args) != 2 || got.args[0] != "--prompt-interactive" {
		t.Fatalf("claude->agy: %+v %v", got, err)
	}
	assertHandoff(t, got.args[1], []string{"Check auth with [REDACTED]", "Bearer [REDACTED]"}, []string{"claude-id-99", fakePat, strings.Repeat("b", 24), "raw tool secret", "internal"})

	xSrc := forkPeer(t, w, "codex", 2)
	writeFile(t, filepath.Join(w.home, ".codex", "sessions", "2026", "12", "22", "rollout-2.jsonl"), strings.Join([]string{
		`{"type":"session_meta","payload":{"id":"codex-id-88","cwd":"` + xSrc.Worktree + `"}}`,
		`{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"# AGENTS.md instructions for /tmp"}]}}`,
		`{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Refactor login and avoid ` + fakeAssign + `"}]}}`,
		`{"type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Refactored login handler."}]}}`,
	}, "\n")+"\n")
	got, err = w.broker.forkTargetSource("abc", 2, "grok")
	if err != nil || got.agent != "grok" || len(got.args) != 2 || got.args[0] != "--" {
		t.Fatalf("codex->grok: %+v %v", got, err)
	}
	assertHandoff(t, got.args[1], []string{"DEMO_API_KEY=[REDACTED]", "Refactored login handler."}, []string{"codex-id-88", "AGENTS.md", strings.Repeat("c", 16)})
}

func TestForkCrossAgentGrokAndAgy(t *testing.T) {
	w := newWorld(t)

	gSrc := forkPeer(t, w, "grok", 3)
	gDir := filepath.Join(w.home, ".grok", "sessions", "ws", "grok-id-77")
	writeFile(t, filepath.Join(gDir, "summary.json"),
		`{"info":{"id":"grok-id-77","cwd":"`+gSrc.Worktree+`"},"updated_at":"2026-12-22T01:00:00Z"}`)
	writeFile(t, filepath.Join(gDir, "chat_history.jsonl"), strings.Join([]string{
		`{"type":"system","content":"system prompt"}`,
		`{"type":"user","synthetic_reason":"hook","content":[{"type":"text","text":"synthetic"}]}`,
		`{"type":"user","content":[{"type":"text","text":"Add endpoint tests"}]}`,
		`{"type":"reasoning","encrypted_content":"abc"}`,
		`{"type":"assistant","content":"Added unit tests for /health."}`,
	}, "\n")+"\n")
	got, err := w.broker.forkTargetSource("abc", 3, "claude")
	if err != nil || got.agent != "claude" || len(got.args) != 2 || got.args[0] != "--" {
		t.Fatalf("grok->claude: %+v %v", got, err)
	}
	assertHandoff(t, got.args[1], []string{"Add endpoint tests", "Added unit tests for /health."}, []string{"grok-id-77", "system prompt", "synthetic"})

	aSrc := forkPeer(t, w, "agy", 4)
	writeAgyDB(t, w.home, "agy-id-66", aSrc.Worktree, "", "2026-12-22 01:00:00+00:00")
	writeAgyTranscript(t, w.home, "agy-id-66", "transcript.jsonl",
		`{"type":"USER_INPUT","content":"Audit https://bob:supersecretpass@example.com/api"}`+"\n"+
			`{"type":"PLANNER_RESPONSE","content":"Audit complete."}`+"\n")
	got, err = w.broker.forkTargetSource("abc", 4, "codex")
	if err != nil || got.agent != "codex" || len(got.args) != 2 || got.args[0] != "--" {
		t.Fatalf("agy->codex: %+v %v", got, err)
	}
	assertHandoff(t, got.args[1], []string{"https://[REDACTED]@example.com/api", "Audit complete."}, []string{"supersecretpass", "agy-id-66"})
}

func TestForkGrokHostTranscriptWhenWorktreeHasNone(t *testing.T) {
	w := newWorld(t)
	id := "733256d5-8af9-4e4a-aee1-7f1dea342745"
	dir := filepath.Join(w.home, ".grok", "agent-host", "projects", "home", "agent-transcripts", id)
	writeFile(t, filepath.Join(dir, id+".jsonl"), strings.Join([]string{
		`{"role":"user","message":{"content":[{"type":"text","text":"continue this grok"}]}}`,
		`{"role":"assistant","message":{"content":[{"type":"text","text":"continuing from grok"}]}}`,
	}, "\n")+"\n")
	got, err := w.broker.forkTargetOf("grok", "agy", w.repo, filepath.Join(t.TempDir(), "missing-super"), id)
	if err != nil || got.agent != "agy" || len(got.args) < 2 {
		t.Fatalf("grok host transcript: %+v %v", got, err)
	}
	assertHandoff(t, got.args[len(got.args)-1], []string{"continue this grok", "continuing from grok"}, []string{id})
}

func TestForkNamedAgentLaunchesTargetInNewWorktree(t *testing.T) {
	needLandlock(t)
	w := newWorld(t)
	w.broker.Keyring = &memKeyring{items: map[string][]byte{
		agyKeyringService + "\x00" + agyKeyringUser: []byte("dummy-token"),
	}}
	bin := filepath.Join(t.TempDir(), "agy")
	writeFile(t, bin, "#!/bin/sh\necho \"args=$* pwd=$(pwd -P) dbus=$DBUS_SESSION_BUS_ADDRESS\"\n")
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	w.broker.Config.Agents["agy"] = agentConfig{Binary: bin}

	cSrc := forkPeer(t, w, "claude", 1)
	cProj := claudeProject(filepath.Join(w.home, ".claude"), cSrc.Worktree)
	writeFile(t, filepath.Join(cProj, "c-9.jsonl"), `{"type":"user","message":{"content":"carry this task forward"}}`+"\n")

	w.inPane("abc", "work")
	peer2 := openTestPeer(t)
	w.desk.panes = map[string]string{"%5": peer2}

	var out, errb bytes.Buffer
	l := Launcher{Broker: w.broker, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb}
	if code := l.Fork([]string{"abc", "1", "agy"}); code != 0 {
		t.Fatalf("fork exited %d: out=%s err=%s", code, out.String(), errb.String())
	}
	var rows []struct {
		Agent    string `json:"agent"`
		Worktree string `json:"worktree"`
	}
	if err := sqlxQuery("SELECT agent, worktree FROM harness_session WHERE id <> "+q(cSrc.ID), &rows); err != nil || len(rows) != 1 || rows[0].Agent != "agy" || rows[0].Worktree == cSrc.Worktree {
		t.Fatalf("new session rows %+v %v", rows, err)
	}
	wt, _ := filepath.EvalSymlinks(rows[0].Worktree)
	if !strings.Contains(out.String(), "--settings ") || !strings.Contains(out.String(), `"trustedWorkspaces"`) || !strings.Contains(out.String(), wt) || !strings.Contains(out.String(), "--prompt-interactive") || !strings.Contains(out.String(), "carry this task forward") || !strings.Contains(out.String(), "pwd="+wt) || !strings.Contains(out.String(), "dbus=unix:path=") {
		t.Fatalf("agy launch output unexpected: %q", out.String())
	}
}

func TestForkCheckAndRefusals(t *testing.T) {
	w := newWorld(t)
	cSrc := forkPeer(t, w, "claude", 1)
	cProj := claudeProject(filepath.Join(w.home, ".claude"), cSrc.Worktree)
	writeFile(t, filepath.Join(cProj, "c-1.jsonl"), `{"type":"user","message":{"content":"hello"}}`+"\n")

	t.Setenv("TMUX", "")
	var out, errb bytes.Buffer
	l := Launcher{Broker: w.broker, Stdout: &out, Stderr: &errb}
	if code := l.Fork([]string{"--check", "abc", "1", "agy"}); code != 0 {
		t.Fatalf("--check failed: %d %s", code, errb.String())
	}
	if n, _ := countWhere("harness_session", "id <> "+q(cSrc.ID)); n != 0 {
		t.Fatalf("--check opened %d sessions", n)
	}

	for _, args := range [][]string{
		{"--check", "abc", "1"},
		{"abc", "1", "bogus"},
		{"super", "1", "claude"},
		{"abc", "0", "claude"},
		{"abc", "1", "agy"},
	} {
		errb.Reset()
		if code := l.Fork(args); code == 0 {
			t.Fatalf("%v was allowed", args)
		}
	}

	forkPeer(t, w, "codex", 2)
	errb.Reset()
	if code := l.Fork([]string{"--check", "abc", "2", "claude"}); code == 0 {
		t.Fatal("source with no conversation passed --check")
	}

	// Source with transcript file containing no usable user/assistant turns is refused for handoff.
	cEmpty := forkPeer(t, w, "claude", 3)
	cEmptyProj := claudeProject(filepath.Join(w.home, ".claude"), cEmpty.Worktree)
	writeFile(t, filepath.Join(cEmptyProj, "c-empty.jsonl"), `{"type":"user","message":{"content":[{"type":"tool_result","text":"only tool output"}]}}`+"\n")
	errb.Reset()
	if code := l.Fork([]string{"--check", "abc", "3", "agy"}); code == 0 {
		t.Fatal("source with no usable turns passed --check")
	}

	t.Setenv("C3PO_SESSION", "s1")
	errb.Reset()
	if code := Fork([]string{"--check", "abc", "1", "claude"}, &out, &errb); code == 0 {
		t.Fatal("Fork allowed inside C3PO_SESSION")
	}
}

func TestAgentOfArgsAndExtractAgentResume(t *testing.T) {
	if got := agentOfArgs([]string{"/opt/bin/grok", "--resume", "g-1"}); got != "grok" {
		t.Fatalf("full path grok = %q", got)
	}
	if got := agentOfArgs([]string{"/usr/bin/agy", "--conversation", "a-1"}); got != "agy" {
		t.Fatalf("full path agy = %q", got)
	}
	if got := agentOfArgs([]string{"node", "/usr/local/bin/claude", "-r", "c-1"}); got != "claude" {
		t.Fatalf("node wrapper claude = %q", got)
	}
	if got := agentOfArgs([]string{"env", "FOO=1", "/usr/local/bin/codex", "resume", "x-1"}); got != "codex" {
		t.Fatalf("env wrapper codex = %q", got)
	}
	if got := agentOfArgs([]string{"/bin/sh", "/tmp/grok", "--resume", "g-2"}); got != "grok" {
		t.Fatalf("sh script grok = %q", got)
	}
	if got := agentOfArgs([]string{"bash", "-c", "echo grok"}); got != "" {
		t.Fatalf("bash -c matched %q", got)
	}
	if got := agentOfArgs([]string{"bash", "-lc", "grok --resume x"}); got != "" {
		t.Fatalf("bash -lc matched %q", got)
	}
	if got := extractAgentResume("grok", []string{"/opt/bin/grok", "--resume", "g-1"}); got != "g-1" {
		t.Fatalf("grok resume = %q", got)
	}
	if got := extractAgentResume("claude", []string{"/opt/bin/claude", "--resume=c-2"}); got != "c-2" {
		t.Fatalf("claude resume = %q", got)
	}
	if got := extractAgentResume("codex", []string{"codex", "resume", "--profile", "p1", "x-3"}); got != "x-3" {
		t.Fatalf("codex resume = %q", got)
	}
	if got := extractAgentResume("agy", []string{"/usr/bin/agy", "--conversation", "a-4"}); got != "a-4" {
		t.Fatalf("agy resume = %q", got)
	}
}

func TestForkGrokAgentHostSessionByWorktreeAndResume(t *testing.T) {
	w := newWorld(t)
	wt := filepath.Join(t.TempDir(), "wt")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	idOld := "11111111-1111-1111-1111-111111111111"
	idNew := "22222222-2222-2222-2222-222222222222"
	writeFile(t, filepath.Join(w.home, ".grok", "agent-host", "sessions", idOld, "meta.json"),
		`{"sessionId":"`+idOld+`","updatedAtMs":1000,"workspacePaths":["`+wt+`"]}`)
	writeFile(t, filepath.Join(w.home, ".grok", "agent-host", "projects", "wt", "agent-transcripts", idOld, idOld+".jsonl"), strings.Join([]string{
		`{"role":"user","message":{"content":[{"type":"text","text":"older resumed grok task"}]}}`,
		`{"role":"assistant","message":{"content":[{"type":"text","text":"older resumed grok reply"}]}}`,
	}, "\n")+"\n")
	writeFile(t, filepath.Join(w.home, ".grok", "agent-host", "sessions", idNew, "meta.json"),
		`{"sessionId":"`+idNew+`","updatedAtMs":2000,"workspacePaths":["`+wt+`"]}`)
	writeFile(t, filepath.Join(w.home, ".grok", "agent-host", "projects", "wt", "agent-transcripts", idNew, idNew+".jsonl"), strings.Join([]string{
		`{"role":"user","message":{"content":[{"type":"text","text":"newest grok task"}]}}`,
		`{"role":"assistant","message":{"content":[{"type":"text","text":"newest grok reply"}]}}`,
	}, "\n")+"\n")

	got, err := w.broker.forkTargetOf("grok", "agy", w.repo, wt, "")
	if err != nil || got.agent != "agy" {
		t.Fatalf("agent-host by worktree: %+v %v", got, err)
	}
	assertHandoff(t, got.args[len(got.args)-1], []string{"newest grok task", "newest grok reply"}, []string{idNew})

	got, err = w.broker.forkTargetOf("grok", "agy", w.repo, wt, idOld)
	if err != nil || got.agent != "agy" {
		t.Fatalf("agent-host by resume: %+v %v", got, err)
	}
	assertHandoff(t, got.args[len(got.args)-1], []string{"older resumed grok task", "older resumed grok reply"}, []string{"newest grok task", idOld})

	same, err := w.broker.forkOf("grok", w.repo, wt, idOld)
	if err != nil || !slices.Equal(same.args, []string{"--resume", idOld, "--fork-session"}) {
		t.Fatalf("same-agent grok with resume: %+v %v", same, err)
	}
}

func TestForkLiveUnharnessedPaneAgent(t *testing.T) {
	w := newWorld(t)
	wt := filepath.Join(t.TempDir(), "linked-wt")
	if _, err := git(w.repo, "worktree", "add", "-b", "test-unharnessed", wt); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = git(w.repo, "worktree", "remove", "--force", wt) })

	sleepBin, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep not found")
	}
	fakeGrok := filepath.Join(t.TempDir(), "grok")
	writeFile(t, fakeGrok, "#!/bin/sh\n"+sleepBin+" 30\n")
	if err := os.Chmod(fakeGrok, 0o755); err != nil {
		t.Fatal(err)
	}
	id := "b05c3f08-26b3-4fdf-902b-c9b54029f714"
	cmd := exec.Command(fakeGrok, "--resume", id)
	cmd.Dir = wt
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	writeFile(t, filepath.Join(w.home, ".grok", "agent-host", "projects", "wt", "agent-transcripts", id, id+".jsonl"), strings.Join([]string{
		`{"role":"user","message":{"content":[{"type":"text","text":"build splitter CRUD"}]}}`,
		`{"role":"assistant","message":{"content":[{"type":"text","text":"splitter CRUD is ready"}]}}`,
	}, "\n")+"\n")

	w.desk.addresses = map[string]string{"genie 1": "unknown-peer-id"}
	w.desk.addressPanes = map[string]string{"genie 1": "%1"}
	w.desk.places = map[string]Place{"%1": {Session: "genie", Kind: "work", PID: cmd.Process.Pid}}

	got, err := w.broker.forkTargetSource("genie", 1, "agy")
	if err != nil {
		t.Fatalf("forkTargetSource unharnessed grok->agy: %v", err)
	}
	wantRepo, _ := filepath.EvalSymlinks(w.repo)
	gotRepo, _ := filepath.EvalSymlinks(got.repo)
	if got.agent != "agy" || gotRepo != wantRepo || len(got.args) != 2 || got.args[0] != "--prompt-interactive" {
		t.Fatalf("unexpected start: %+v (want repo %s)", got, wantRepo)
	}
	assertHandoff(t, got.args[1], []string{"build splitter CRUD", "splitter CRUD is ready"}, []string{id})

	same, err := w.broker.forkSource("genie", 1)
	if err != nil {
		t.Fatalf("forkSource unharnessed grok: %v", err)
	}
	if same.agent != "grok" || !slices.Equal(same.args, []string{"--resume", id, "--fork-session"}) {
		t.Fatalf("unexpected same-agent start: %+v", same)
	}
}

func TestAgyTrustArgsMergesExistingAndRespectsExplicitSettings(t *testing.T) {
	home := t.TempDir()
	wt := filepath.Join(t.TempDir(), "wt")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(agyStateDir(home), "settings.json"), `{"trustedWorkspaces":["/existing/ws"]}`)

	got := agyTrustArgs(home, []string{wt, wt}, []string{"--prompt-interactive", "hi"})
	if len(got) != 4 || got[0] != "--settings" || got[2] != "--prompt-interactive" || got[3] != "hi" {
		t.Fatalf("agyTrustArgs = %q", got)
	}
	if !strings.Contains(got[1], `"/existing/ws"`) || !strings.Contains(got[1], wt) {
		t.Fatalf("settings json missing workspaces: %s", got[1])
	}

	explicit := []string{"--settings", `{"model":"x"}`, "--prompt-interactive", "hi"}
	if keep := agyTrustArgs(home, []string{wt}, explicit); !slices.Equal(keep, explicit) {
		t.Fatalf("explicit --settings altered: %q", keep)
	}
}

func TestCleanForkDirFallsBackToHomeOnBrokenGitfile(t *testing.T) {
	home := t.TempDir()
	orphan := filepath.Join(home, "old-worktree")
	if err := os.MkdirAll(orphan, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(orphan, ".git"), []byte("gitdir: /nonexistent/retired/.git/worktrees/w1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := cleanForkDir(orphan, home); got != home {
		t.Fatalf("cleanForkDir(orphan) = %q, want %q", got, home)
	}
	plain := filepath.Join(home, "plain-dir")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := cleanForkDir(plain, home); got != plain {
		t.Fatalf("cleanForkDir(plain) = %q, want %q", got, plain)
	}
}
