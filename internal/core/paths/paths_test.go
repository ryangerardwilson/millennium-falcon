package paths

import (
	"path/filepath"
	"testing"
)

func TestParseBotAcceptsOnlyTheFourShipboardBots(t *testing.T) {
	for _, want := range []Bot{BotR2D2, BotK2SO, BotC3PO, BotR3X, BotL337} {
		got, ok := ParseBot(string(want))
		if !ok || got != want {
			t.Fatalf("ParseBot(%q) = (%q, %v), want (%q, true)", want, got, ok, want)
		}
	}
	for _, bad := range []string{"", "cockpit", "km", "musica", "tesseract"} {
		if _, ok := ParseBot(bad); ok {
			t.Fatalf("ParseBot(%q) unexpectedly succeeded", bad)
		}
	}
}

func TestResolveUsesHomeDotMFAndIgnoresForeignMFRoot(t *testing.T) {
	t.Setenv("MF_ROOT", "/tmp/custom-mf")
	otherHome := t.TempDir()
	layout := Resolve(otherHome)
	if layout.Root != filepath.Join(otherHome, ".mf") {
		t.Fatalf("Root = %q, want %q", layout.Root, filepath.Join(otherHome, ".mf"))
	}
	if got, want := layout.BotConfig(BotR2D2), filepath.Join(otherHome, ".mf", "config", "bots", "r2d2", "config.yaml"); got != want {
		t.Fatalf("BotConfig = %q, want %q", got, want)
	}
	if got, want := layout.ShipConfig(), filepath.Join(otherHome, ".mf", "config", "ship.yaml"); got != want {
		t.Fatalf("ShipConfig = %q, want %q", got, want)
	}
}

func TestResolveHonorsMFRootForProcessHome(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "ship")
	t.Setenv("MF_ROOT", custom)
	layout := Resolve("")
	if layout.Root != custom {
		t.Fatalf("Root = %q, want %q", layout.Root, custom)
	}
}
