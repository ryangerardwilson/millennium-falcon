package clihelp

import (
	"bytes"
	"strings"
	"testing"
)

func TestPlainRenderingAlignsColumnsAndStripsBackticks(t *testing.T) {
	doc := Doc{
		Name:    "mf",
		Version: "9.3.7",
		Summary: "Personal OS overlay above Omarchy.",
		Usage:   []string{"mf <command> [args...]"},
		Sections: []Section{
			{
				Title: "Bots",
				Rows: []Row{
					{Command: "mf r2d2 <tool>", Summary: "Tooling bot"},
					{Command: "mf k2so", Summary: "Security harness"},
				},
			},
		},
		Hints: []string{"Run `mf r2d2 help` for tooling commands."},
	}

	got := doc.Plain()
	if strings.Contains(got, "\033[") {
		t.Fatalf("plain output contains ANSI escapes:\n%q", got)
	}
	if strings.Contains(got, "`") {
		t.Fatalf("plain output retained backticks:\n%s", got)
	}
	for _, want := range []string{
		"mf  v9.3.7\n",
		"Personal OS overlay above Omarchy.\n",
		"USAGE\n  mf <command> [args...]\n",
		"BOTS\n",
		"  mf r2d2 <tool>    Tooling bot\n",
		"  mf k2so           Security harness\n",
		"Run mf r2d2 help for tooling commands.\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestStyledRenderingHighlightsPlaceholdersAndCommands(t *testing.T) {
	doc := Doc{
		Name:    "mf",
		Version: "9.3.7",
		Usage:   []string{"mf fork <session> [agent]"},
		Hints:   []string{"Try `mf help`."},
	}
	got := doc.Format(true)
	if !strings.Contains(got, ansiTitle+"mf"+ansiReset) {
		t.Fatalf("missing styled title: %q", got)
	}
	if !strings.Contains(got, ansiArg+"<session>"+ansiReset) {
		t.Fatalf("missing styled placeholder: %q", got)
	}
	if !strings.Contains(got, ansiCmd+"mf help"+ansiReset) {
		t.Fatalf("missing styled inline hint code: %q", got)
	}
}

func TestRenderToBufferEmitsPlainText(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "")
	var buf bytes.Buffer
	Doc{Name: "mf", Version: "9.3.7"}.Render(&buf)
	if strings.Contains(buf.String(), "\033[") {
		t.Fatalf("non-TTY buffer got ANSI escapes: %q", buf.String())
	}
}
