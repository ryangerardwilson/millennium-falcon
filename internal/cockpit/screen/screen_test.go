package screen

import (
	"bytes"
	"testing"
)

func TestLaunchPassesTheScreenArguments(t *testing.T) {
	var out, errb bytes.Buffer
	code := Launch("o", []string{"help"}, &out, &errb)
	text := out.String() + errb.String()
	if code != 0 || !bytes.Contains([]byte(text), []byte("o")) {
		t.Fatalf("code %d\n%s", code, text)
	}
	if code := Launch("web", nil, &out, &errb); code != 2 {
		t.Fatalf("web must not be in cockpit: code %d", code)
	}
}

func TestCockpitOwnsCrusadeKMAndExcludesWeb(t *testing.T) {
	if Known("web") || Own("web") {
		t.Fatal("web must live in mf c3po, not cockpit")
	}
	if !Known("crusade") || !Own("crusade") {
		t.Fatal("crusade must be a cockpit screen")
	}
	if !Known("km") || !Own("km") {
		t.Fatal("km must be a cockpit screen")
	}
	if Known("musica") || Known("r3x") {
		t.Fatal("r3x/musica is a bot, not a cockpit screen")
	}
}

func TestOwnScreensAreNotSentToR2D2Screen(t *testing.T) {
	for _, name := range []string{"crusade", "km", "looptab", "health", "rec", "docs", "skills"} {
		var out, errb bytes.Buffer
		if code := Launch(name, []string{"help"}, &out, &errb); code != 2 || !bytes.Contains(errb.Bytes(), []byte("unknown screen")) {
			t.Fatalf("%s %d\n%s", name, code, out.String()+errb.String())
		}
	}
}
