package parser

import (
	"strings"
	"testing"
)

func TestParseBackslashContinuation(t *testing.T) {
	file, err := Parse(`
hourly gdrive sync \
    run ? notify heading "gdrive" body "backup finished" : \
    notify heading "gdrive" body "backup failed"
`, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Jobs) != 1 {
		t.Fatalf("jobs %d", len(file.Jobs))
	}
	job := file.Jobs[0]
	if job.Schedule != "hourly" {
		t.Fatalf("schedule %q", job.Schedule)
	}
	if job.Line != 2 {
		t.Fatalf("line %d", job.Line)
	}
	got := job.Steps[0].Display()
	if !strings.Contains(got, "gdrive sync run") {
		t.Fatalf("action %q", got)
	}
	if strings.Contains(job.Raw, `\`) {
		t.Fatalf("raw still has backslash: %q", job.Raw)
	}
}

func TestParseQuotedBlock(t *testing.T) {
	file, err := Parse(`
daily 5am @codex "
First sentence.
Second sentence.
" ? notify heading "gmail" body "ok"
`, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Jobs) != 1 {
		t.Fatalf("jobs %d", len(file.Jobs))
	}
	prompt := file.Jobs[0].Steps[0].Prompt
	if !strings.Contains(prompt, "First sentence.") || !strings.Contains(prompt, "Second sentence.") {
		t.Fatalf("prompt %q", prompt)
	}
	if !strings.Contains(prompt, "\n") {
		t.Fatalf("expected newline in block prompt: %q", prompt)
	}
}

func TestParseBackslashInsideQuotes(t *testing.T) {
	file, err := Parse(`
daily 11am @codex "Hello \
    world."
`, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	prompt := file.Jobs[0].Steps[0].Prompt
	if prompt != "Hello world." {
		t.Fatalf("prompt %q", prompt)
	}
}

func TestParseTripleQuotedPrompt(t *testing.T) {
	file, err := Parse(`
daily 5am @codex """
First sentence.
Second sentence.
"""
? notify heading "gmail" body "ok"
: notify heading "gmail" body "fail"
`, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Jobs) != 1 {
		t.Fatalf("jobs %d", len(file.Jobs))
	}
	job := file.Jobs[0]
	if job.Line != 2 {
		t.Fatalf("line %d", job.Line)
	}
	prompt := job.Steps[0].Prompt
	if prompt != "First sentence.\nSecond sentence.\n" {
		t.Fatalf("prompt %q", prompt)
	}
	disp := job.Steps[0].Display()
	if !strings.Contains(disp, "notify heading") {
		t.Fatalf("missing outcome: %q", disp)
	}
}

func TestParseRejectsTrailingContinuation(t *testing.T) {
	_, err := Parse("hourly gdrive \\", "UTC")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "trailing line continuation") {
		t.Fatalf("err %v", err)
	}
}
