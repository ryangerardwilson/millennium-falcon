package looptab

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/catalog"
)

func TestHelpNamesTheRunAndTheEdit(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"help"}, &out, &errb); code != 0 {
		t.Fatalf("help %d\n%s", code, errb.String())
	}
	for _, want := range []string{"mf cockpit looptab", "enter runs the selected job now", "e edits the jobs file in vim"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q\n%s", want, out.String())
		}
	}
	out.Reset()
	if code := Run([]string{"version"}, &out, &errb); code != 0 || !strings.HasPrefix(out.String(), "mf cockpit looptab ") {
		t.Fatalf("version %d %s", code, out.String())
	}
	errb.Reset()
	if code := Run([]string{"extra"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "mf cockpit looptab") {
		t.Fatalf("extra %d %s", code, errb.String())
	}
	errb.Reset()
	if code := Run([]string{"--resume"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "mf cockpit looptab") {
		t.Fatalf("resume %d %s", code, errb.String())
	}
}

func TestCatalogSubcommandsDispatchInProcess(t *testing.T) {
	t.Setenv("MF_ROOT", t.TempDir())
	var out, errb bytes.Buffer
	if code := Run([]string{"list"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "no jobs files") {
		t.Fatalf("list %d %q %q", code, out.String(), errb.String())
	}
}

func TestEditorInstallsAfterVim(t *testing.T) {
	var calls []string
	e := editor{
		lookVim:  func() (string, error) { return "/bin/vim", nil },
		jobsFile: func() (string, error) { calls = append(calls, "jobs"); return "/x/jobs", nil },
		install:  func() (int, error) { calls = append(calls, "install"); return 2, nil },
		open: func(vim, path string) error {
			calls = append(calls, "open "+vim+" "+path)
			return nil
		},
	}
	n, err := e.edit()
	if err != nil || n != 2 || strings.Join(calls, ",") != "jobs,open /bin/vim /x/jobs,install" {
		t.Fatalf("n %d err %v calls %v", n, err, calls)
	}
}

func TestEditorWithoutVimTouchesNothing(t *testing.T) {
	called := false
	e := editor{
		lookVim:  func() (string, error) { return "", errors.New("not found") },
		jobsFile: func() (string, error) { called = true; return "", nil },
		install:  func() (int, error) { called = true; return 0, nil },
		open:     func(string, string) error { called = true; return nil },
	}
	if _, err := e.edit(); !errors.Is(err, errNoVim) || err.Error() != "vim is not on PATH" || called {
		t.Fatalf("err %v called %v", err, called)
	}
}

func TestEditorDoesNotInstallWhenVimFails(t *testing.T) {
	installed := false
	e := editor{
		lookVim:  func() (string, error) { return "vim", nil },
		jobsFile: func() (string, error) { return "/x/jobs", nil },
		install:  func() (int, error) { installed = true; return 0, nil },
		open:     func(string, string) error { return errors.New("exit status 1") },
	}
	if _, err := e.edit(); err == nil || installed {
		t.Fatalf("err %v installed %v", err, installed)
	}
}

func TestEditWithNothingRegisteredUsesCockpitTemplate(t *testing.T) {
	t.Setenv("MF_ROOT", t.TempDir())
	e := editor{
		lookVim:  func() (string, error) { return "vim", nil },
		jobsFile: catalog.JobsFile,
		install:  catalog.Install,
		open: func(_, path string) error {
			body, err := os.ReadFile(path)
			if err != nil || !strings.Contains(string(body), "# Schedules:") {
				t.Fatalf("template %s %v", body, err)
			}
			return os.WriteFile(path, []byte("hourly mf r2d2 gmail tidy\n"), 0o644)
		},
	}
	n, err := e.edit()
	if err != nil || n != 1 {
		t.Fatalf("n %d err %v", n, err)
	}
	jobs, err := catalog.JobsFile()
	if err != nil {
		t.Fatal(err)
	}
	if body, err := os.ReadFile(jobs); err != nil || !strings.Contains(string(body), "hourly mf r2d2 gmail tidy") {
		t.Fatalf("jobs %s %v", body, err)
	}
	if again, err := catalog.Install(); err != nil || again != 1 {
		t.Fatalf("install again %d %v", again, err)
	}
	if filepath.Dir(jobs) != catalog.ConfigDir() {
		t.Fatalf("unexpected jobs dir %s", jobs)
	}
}
