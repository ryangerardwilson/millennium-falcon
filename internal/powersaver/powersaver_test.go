package powersaver

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnOffToggleStatus(t *testing.T) {
	t.Setenv("MF_ROOT", t.TempDir())
	t.Setenv("POWERSAVER_STATE_FILE", "")

	refreshed := 0
	prev := refreshLive
	refreshLive = func(string) { refreshed++ }
	t.Cleanup(func() { refreshLive = prev })

	var out, errOut bytes.Buffer

	// Default is off.
	if code := Run(nil, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "powersaver off" {
		t.Fatalf("default status: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}

	// Turn on.
	out.Reset()
	if code := Run([]string{"on"}, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "powersaver on" {
		t.Fatalf("on: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if !Enabled("") || refreshed != 1 {
		t.Fatalf("expected enabled=true refreshed=1, got enabled=%v refreshed=%d", Enabled(""), refreshed)
	}

	// Status reports on.
	out.Reset()
	if code := Run([]string{"status"}, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "powersaver on" {
		t.Fatalf("status on: code=%d out=%q", code, out.String())
	}

	// Turn off.
	out.Reset()
	if code := Run([]string{"off"}, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "powersaver off" {
		t.Fatalf("off: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	if Enabled("") || refreshed != 2 {
		t.Fatalf("expected enabled=false refreshed=2, got enabled=%v refreshed=%d", Enabled(""), refreshed)
	}

	// Toggle off -> on -> off.
	out.Reset()
	if code := Run([]string{"toggle"}, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "powersaver on" {
		t.Fatalf("toggle 1: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := Run([]string{"toggle"}, &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "powersaver off" {
		t.Fatalf("toggle 2: code=%d out=%q", code, out.String())
	}
}

func TestHelpAndBadArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"help"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "mf powersaver") {
		t.Fatalf("help: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"bogus"}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "mf powersaver on") {
		t.Fatalf("bad arg: code=%d err=%q", code, errOut.String())
	}
}

func TestPowerStateScriptHonorsPowersaver(t *testing.T) {
	script, err := filepath.Abs(filepath.Join("..", "..", "desktop", "quickshell", "omarchy-bar", "power-state.sh"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	psDir := filepath.Join(root, "power_supply")
	acDir := filepath.Join(psDir, "AC")
	batDir := filepath.Join(psDir, "BAT0")
	if err := os.MkdirAll(acDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(batDir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(acDir, "type"), []byte("Mains\n"), 0o644)
	_ = os.WriteFile(filepath.Join(acDir, "online"), []byte("1\n"), 0o644)
	_ = os.WriteFile(filepath.Join(batDir, "capacity"), []byte("85\n"), 0o644)
	_ = os.WriteFile(filepath.Join(batDir, "status"), []byte("Charging\n"), 0o644)

	stateFile := filepath.Join(root, "powersaver")
	runScript := func() (onAC, ps, anim bool) {
		t.Helper()
		cmd := exec.Command("bash", script)
		cmd.Env = append(os.Environ(),
			"POWER_SUPPLY_DIR="+psDir,
			"POWER_STATE_APPLY_SHADER=0",
			"POWERSAVER_STATE_FILE="+stateFile,
		)
		raw, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("power-state.sh failed: %v\n%s", err, raw)
		}
		var payload struct {
			OnAC              bool `json:"on_ac"`
			Powersaver        bool `json:"powersaver"`
			AnimationsEnabled bool `json:"animations_enabled"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Fatalf("unmarshal %q: %v", raw, err)
		}
		return payload.OnAC, payload.Powersaver, payload.AnimationsEnabled
	}

	// AC online + powersaver off -> animations enabled.
	if onAC, ps, anim := runScript(); !onAC || ps || !anim {
		t.Fatalf("AC + off: got on_ac=%v powersaver=%v anim=%v", onAC, ps, anim)
	}

	// AC online + powersaver on -> animations disabled.
	_ = os.WriteFile(stateFile, []byte("on\n"), 0o600)
	if onAC, ps, anim := runScript(); !onAC || !ps || anim {
		t.Fatalf("AC + on: got on_ac=%v powersaver=%v anim=%v", onAC, ps, anim)
	}

	// AC offline + powersaver off -> animations disabled.
	_ = os.WriteFile(stateFile, []byte("off\n"), 0o600)
	_ = os.WriteFile(filepath.Join(acDir, "online"), []byte("0\n"), 0o644)
	_ = os.WriteFile(filepath.Join(batDir, "status"), []byte("Discharging\n"), 0o644)
	if onAC, ps, anim := runScript(); onAC || ps || anim {
		t.Fatalf("Battery + off: got on_ac=%v powersaver=%v anim=%v", onAC, ps, anim)
	}
}
