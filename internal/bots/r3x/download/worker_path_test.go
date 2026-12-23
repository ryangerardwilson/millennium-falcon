package download

import (
	"errors"
	"testing"
)

func TestWorkerPathIsMFOnPath(t *testing.T) {
	old := lookPath
	defer func() { lookPath = old }()
	lookPath = func(name string) (string, error) {
		if name != "mf" {
			t.Fatalf("looked up %q", name)
		}
		return "/opt/bin/mf", nil
	}
	path, err := workerPath()
	if err != nil || path != "/opt/bin/mf" {
		t.Fatalf("%q %v", path, err)
	}
	cmd := workerCommand(path)
	if cmd.Path != "/opt/bin/mf" || len(cmd.Args) != 3 || cmd.Args[1] != "r3x" || cmd.Args[2] != "download-worker" || !cmd.SysProcAttr.Setsid {
		t.Fatalf("%q %#v", cmd.Path, cmd.Args)
	}
}

func TestSpawnFailsWithoutMusicaOnPath(t *testing.T) {
	old := lookPath
	defer func() { lookPath = old }()
	missing := errors.New(`exec: "musica": executable file not found in $PATH`)
	lookPath = func(string) (string, error) { return "", missing }
	if err := spawnDetached(); !errors.Is(err, missing) {
		t.Fatalf("spawn %v", err)
	}
}
