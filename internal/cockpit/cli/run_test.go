package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestCockpitHelpListsCrusadeAndKMAndExcludesWeb(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"cockpit"}, &out, &errb); code != 0 {
		t.Fatalf("code %d", code)
	}
	text := out.String()
	for _, want := range []string{"mf cockpit", "crusade [args...]", "km [status|help]", "mf c3po", "health", "looptab"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in help:\n%s", want, text)
		}
	}
}

func TestCockpitRejectsWebScreen(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"cockpit", "web"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "unknown screen") {
		t.Fatalf("web must not run in cockpit: code=%d err=%s", code, errb.String())
	}
}

func TestCockpitDispatchesCrusadeAndKMHelp(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"cockpit", "crusade", "help"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "crusade") {
		t.Fatalf("crusade help: code=%d out=%s err=%s", code, out.String(), errb.String())
	}
	out.Reset()
	errb.Reset()
	if code := Run([]string{"cockpit", "km", "help"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "mf cockpit km") {
		t.Fatalf("km help: code=%d out=%s err=%s", code, out.String(), errb.String())
	}
}

func TestCockpitVersion(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"cockpit", "version"}, &out, &errb); code != 0 || !strings.HasPrefix(out.String(), "mf cockpit ") {
		t.Fatalf("version: code=%d out=%q", code, out.String())
	}
}
