package harness

import (
	"bytes"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/brokerwire"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/sqlxdb"
)

func installFakeWLCopy(t *testing.T, w *world, script string) {
	t.Helper()
	bin := t.TempDir()
	path := filepath.Join(bin, "wl-copy")
	writeFile(t, path, script)
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	w.broker.Env = setEnv(w.broker.Env, "PATH", bin+":"+envValue(w.broker.Env, "PATH"))
}

func TestBrokerClippyCopiesOutsideSandboxAndHidesText(t *testing.T) {
	w := newWorld(t)
	dir := t.TempDir()
	installFakeWLCopy(t, w, "#!/bin/sh\necho \"$WAYLAND_DISPLAY\" > "+dir+"/display\necho \"$XDG_RUNTIME_DIR\" > "+dir+"/runtime\ncat > "+dir+"/clip\n")
	listenAt(t, filepath.Join(w.run, "wayland-1"))
	// Simulate broker started without WAYLAND_DISPLAY in its environment.
	s := w.session()

	var out, errb bytes.Buffer
	secret := "line one\nsecret-token-xyz\n"
	code, err := brokerwire.Call(s.Socket, brokerwire.Request{Op: "clippy", Stdin: []byte(secret)}, &out, &errb)
	if err != nil || code != 0 || out.String() != "copied\n" || errb.Len() != 0 {
		t.Fatalf("code=%d err=%v out=%q errb=%q", code, err, out.String(), errb.String())
	}
	if got := readFile(t, filepath.Join(dir, "clip")); got != secret {
		t.Fatalf("clipboard = %q, want %q", got, secret)
	}
	if got := readFile(t, filepath.Join(dir, "display")); got != "wayland-1\n" {
		t.Fatalf("WAYLAND_DISPLAY = %q, want wayland-1", got)
	}
	if got := readFile(t, filepath.Join(dir, "runtime")); got != w.run+"\n" {
		t.Fatalf("XDG_RUNTIME_DIR = %q, want %q", got, w.run)
	}

	var steps []struct {
		Action  string `json:"action"`
		Outcome string `json:"outcome"`
		Detail  string `json:"detail"`
	}
	if err := sqlxdb.Query("SELECT action, outcome, detail FROM harness_step WHERE session_id = "+q(s.ID), &steps); err != nil {
		t.Fatal(err)
	}
	if len(steps) != 1 || steps[0].Detail != "c3po clippy" || strings.Contains(steps[0].Detail, "secret") {
		t.Fatalf("steps = %#v", steps)
	}
}

func TestBrokerClippyReplacesStaleWaylandDisplay(t *testing.T) {
	w := newWorld(t)
	dir := t.TempDir()
	installFakeWLCopy(t, w, "#!/bin/sh\necho \"$WAYLAND_DISPLAY\" > "+dir+"/display\ncat > "+dir+"/clip\n")
	// Create a dead wayland-0 socket, a lock file, and a live wayland-1 socket.
	writeFile(t, filepath.Join(w.run, "wayland-0.lock"), "")
	dead, err := net.Listen("unix", filepath.Join(w.run, "wayland-0"))
	if err != nil {
		t.Fatal(err)
	}
	_ = dead.Close()
	listenAt(t, filepath.Join(w.run, "wayland-1"))
	w.broker.Env = append(w.broker.Env, "WAYLAND_DISPLAY=wayland-0")
	s := w.session()

	var out, errb bytes.Buffer
	code, err := brokerwire.Call(s.Socket, brokerwire.Request{Op: "clippy", Stdin: []byte("hello")}, &out, &errb)
	if err != nil || code != 0 {
		t.Fatalf("code=%d err=%v errb=%q", code, err, errb.String())
	}
	if got := readFile(t, filepath.Join(dir, "display")); got != "wayland-1\n" {
		t.Fatalf("WAYLAND_DISPLAY = %q, want wayland-1", got)
	}
}

func TestBrokerClippyErrorsAndEmptyRefusal(t *testing.T) {
	w := newWorld(t)
	s := w.session()

	var out, errb bytes.Buffer
	if code, err := brokerwire.Call(s.Socket, brokerwire.Request{Op: "clippy"}, &out, &errb); err != nil || code != 2 {
		t.Fatalf("empty: code=%d err=%v errb=%q", code, err, errb.String())
	}
	out.Reset()
	errb.Reset()
	w.broker.Env = setEnv(w.broker.Env, "PATH", t.TempDir())
	if code, err := brokerwire.Call(s.Socket, brokerwire.Request{Op: "clippy", Stdin: []byte("secret")}, &out, &errb); err != nil || code != 1 || errb.String() != "wl-copy is required.\n" {
		t.Fatalf("missing wl-copy: code=%d err=%v errb=%q", code, err, errb.String())
	}
	out.Reset()
	errb.Reset()
	installFakeWLCopy(t, w, "#!/bin/sh\ncat >/dev/null\nexit 1\n")
	if code, err := brokerwire.Call(s.Socket, brokerwire.Request{Op: "clippy", Stdin: []byte("secret")}, &out, &errb); err != nil || code != 1 || errb.String() != "Unable to copy to the clipboard.\n" {
		t.Fatalf("failing wl-copy: code=%d err=%v errb=%q", code, err, errb.String())
	}
	if strings.Contains(errb.String(), "secret") {
		t.Fatalf("stderr leaked text: %q", errb.String())
	}
}

func TestCopyApplyLineDiscoversLiveWaylandWhenUnset(t *testing.T) {
	w := newWorld(t)
	dir := t.TempDir()
	installFakeWLCopy(t, w, "#!/bin/sh\necho \"$WAYLAND_DISPLAY\" > "+dir+"/display\ncat > "+dir+"/clip\n")
	listenAt(t, filepath.Join(w.run, "wayland-2"))

	var errb bytes.Buffer
	w.broker.copyApplyLine("k2so harness gh apply --session s1 --expect-hash abc", &errb)
	if !strings.Contains(errb.String(), "is on the clipboard") {
		t.Fatalf("stderr = %q", errb.String())
	}
	if got := readFile(t, filepath.Join(dir, "display")); got != "wayland-2\n" {
		t.Fatalf("WAYLAND_DISPLAY = %q, want wayland-2", got)
	}
	if got := readFile(t, filepath.Join(dir, "clip")); got != "k2so harness gh apply --session s1 --expect-hash abc" {
		t.Fatalf("clip = %q", got)
	}
}
