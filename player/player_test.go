package player

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunPrintsThePlayerHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code %d %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "mf r3x") || !strings.Contains(stdout.String(), "mf r3x serve") {
		t.Fatalf("%s", stdout.String())
	}
}
