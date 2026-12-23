package harness

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/brokerwire"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/sqlxdb"
)

func installFakeC3po(t *testing.T, w *world, script string) {
	t.Helper()
	bin := t.TempDir()
	path := filepath.Join(bin, "c3po")
	writeFile(t, path, script)
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	w.broker.Env = setEnv(w.broker.Env, "PATH", bin+":"+envValue(w.broker.Env, "PATH"))
}

func TestBrokerGmailRunsOutsideSandboxAndRedactsInlineBody(t *testing.T) {
	w := newWorld(t)
	dir := t.TempDir()
	installFakeC3po(t, w, "#!/bin/sh\n"+
		"printf '%s\\n' \"$*\" > "+dir+"/args\n"+
		"printf '%s\\n' \"$PWD\" > "+dir+"/pwd\n"+
		"printf '%s|%s|%s\\n' \"${C3PO_BROKER:-}\" \"${C3PO_SESSION:-}\" \"${C3PO_ACTOR:-}\" > "+dir+"/env\n"+
		"echo 'sent message_id=m1 thread_id=t1'\n")
	s := w.session()

	var out, errb bytes.Buffer
	args := []string{"1", "send", "to", "boss", "subject", "Update", "body", "top-secret-body"}
	code, err := brokerwire.Call(s.Socket, brokerwire.Request{Op: "gmail", Args: args, Dir: s.Scratch}, &out, &errb)
	if err != nil || code != 0 || errb.Len() != 0 {
		t.Fatalf("code=%d err=%v out=%q errb=%q", code, err, out.String(), errb.String())
	}
	if !strings.Contains(out.String(), "sent message_id=m1") {
		t.Fatalf("stdout = %q", out.String())
	}
	if got := strings.TrimSpace(readFile(t, filepath.Join(dir, "args"))); got != "gmail 1 send to boss subject Update body top-secret-body" {
		t.Fatalf("args = %q", got)
	}
	if got := strings.TrimSpace(readFile(t, filepath.Join(dir, "pwd"))); got != s.Scratch {
		t.Fatalf("pwd = %q, want %q", got, s.Scratch)
	}
	if got := strings.TrimSpace(readFile(t, filepath.Join(dir, "env"))); got != "||" {
		t.Fatalf("sandbox env leaked to operator c3po: %q", got)
	}

	var steps []struct {
		Action  string `json:"action"`
		Outcome string `json:"outcome"`
		Detail  string `json:"detail"`
	}
	if err := sqlxdb.Query("SELECT action, outcome, detail FROM harness_step WHERE session_id = "+q(s.ID), &steps); err != nil {
		t.Fatal(err)
	}
	if len(steps) != 1 || strings.Contains(steps[0].Detail, "top-secret-body") || !strings.Contains(steps[0].Detail, "body <redacted>") {
		t.Fatalf("steps = %#v", steps)
	}
}

func TestBrokerGmailMissingBinaryRefusesCleanly(t *testing.T) {
	w := newWorld(t)
	w.broker.Env = setEnv(w.broker.Env, "PATH", t.TempDir())
	s := w.session()

	var out, errb bytes.Buffer
	code, err := brokerwire.Call(s.Socket, brokerwire.Request{Op: "gmail", Args: []string{"accounts", "list"}}, &out, &errb)
	if err != nil || code != 127 || !strings.Contains(errb.String(), "c3po: broker:") {
		t.Fatalf("code=%d err=%v errb=%q", code, err, errb.String())
	}
}
