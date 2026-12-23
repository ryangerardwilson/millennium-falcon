package catalog

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegisterListShowRemoveAndRelativeStorage(t *testing.T) {
	mfRoot := t.TempDir()
	t.Setenv("MF_ROOT", mfRoot)

	cfgDir := ConfigDir()
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	jobA := filepath.Join(cfgDir, "l337")
	if err := os.WriteFile(jobA, []byte("every 15m mf l337 harvest\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	if code := Command([]string{"register", jobA}, &out, &errb); code != 0 {
		t.Fatalf("register failed: %d %s", code, errb.String())
	}

	rawCatalog, err := os.ReadFile(recordPath())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawCatalog), `"path": "l337"`) {
		t.Fatalf("expected relative path inside config dir, got:\n%s", rawCatalog)
	}

	sched, err := os.ReadFile(SchedulePath())
	if err != nil || !strings.Contains(string(sched), "every 15m mf l337 harvest") {
		t.Fatalf("schedule missing job: %s %v", sched, err)
	}

	out.Reset()
	if code := Command([]string{"list"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "l337\t"+jobA) {
		t.Fatalf("list: %d %q", code, out.String())
	}

	out.Reset()
	if code := Command([]string{"show", "l337"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "every 15m mf l337 harvest") {
		t.Fatalf("show: %d %q", code, out.String())
	}

	out.Reset()
	if code := Command([]string{"remove", "l337"}, &out, &errb); code != 0 {
		t.Fatalf("remove: %d %s", code, errb.String())
	}
}

func TestJobsFileCreatesTemplateAndRenderIfMissing(t *testing.T) {
	mfRoot := t.TempDir()
	t.Setenv("MF_ROOT", mfRoot)

	path, err := JobsFile()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(path, ConfigDir()) {
		t.Fatalf("expected jobs file under %s, got %s", ConfigDir(), path)
	}
	if err := os.Remove(SchedulePath()); err != nil {
		t.Fatal(err)
	}
	n, err := RenderIfMissing()
	if err != nil || n != 1 {
		t.Fatalf("RenderIfMissing: n=%d err=%v", n, err)
	}
	if _, err := os.Stat(SchedulePath()); err != nil {
		t.Fatalf("schedule not rendered: %v", err)
	}
}
