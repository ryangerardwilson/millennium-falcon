package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/version"
)

func TestVersionPrintsTheRelease(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"k2so", "version"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d %s", code, errb.String())
	}
	if strings.TrimSpace(out.String()) != version.String() {
		t.Fatalf("version %q", out.String())
	}
}

func TestHelpNamesTheHarnessAndLeavesToolsOnC3po(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"k2so", "help"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d %s", code, errb.String())
	}
	text := out.String()
	if !strings.Contains(text, "k2so grok") && !strings.Contains(text, "k2so claude|codex|grok|agy") {
		t.Fatalf("help %q", text)
	}
	if !strings.Contains(text, "mf r2d2") {
		t.Fatalf("help does not leave tools on c3po: %q", text)
	}
	if !strings.Contains(text, "k2so fork <session> <position> [<agent>]") {
		t.Fatalf("help missing fork shape: %q", text)
	}
	if strings.Contains(text, "continue") {
		t.Fatalf("help still names continue: %q", text)
	}
}

func TestContinueIsUnknownCommand(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"k2so", "continue", "abc", "1", "claude"}, &out, &errb); code != 2 {
		t.Fatalf("continue exited %d, want 2: %s", code, errb.String())
	}
}
