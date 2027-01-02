package tesseract_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallerInstallsUpgradedScreensaver(t *testing.T) {
	homeDir, sourceBinary := installerHome(t)
	_ = runInstaller(t, homeDir, "", "from", sourceBinary)

	dir := filepath.Join(homeDir, ".config", "quickshell", "omarchy-screensaver")
	for _, name := range []string{"shell.qml", "TesseractField.qml", "MatrixRain.qml", "CornerTicks.qml", "status.sh"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("missing installed screensaver file %s: %v", name, err)
		}
	}

	statusInfo, err := os.Stat(filepath.Join(dir, "status.sh"))
	if err != nil || statusInfo.Mode().Perm() != 0o755 {
		t.Fatalf("status.sh mode = %v %v", statusInfo, err)
	}

	shellBytes, err := os.ReadFile(filepath.Join(dir, "shell.qml"))
	if err != nil {
		t.Fatalf("read shell.qml: %v", err)
	}
	shellText := string(shellBytes)
	for _, want := range []string{
		"model: Quickshell.screens",
		"TesseractField {",
		"MatrixRain {",
		"CornerTicks {",
		`"/musica/control.sock"`,
		`socket.write("watch\n")`,
		"file://" + homeDir + "/.config/omarchy/current/background",
	} {
		if !strings.Contains(shellText, want) {
			t.Fatalf("installed shell.qml missing %q", want)
		}
	}
	if strings.Contains(shellText, "@HOME@") {
		t.Fatalf("installed shell.qml still contains unexpanded @HOME@")
	}

	fieldBytes, err := os.ReadFile(filepath.Join(dir, "TesseractField.qml"))
	if err != nil {
		t.Fatalf("read TesseractField.qml: %v", err)
	}
	fieldText := string(fieldBytes)
	for _, want := range []string{
		"rotate4D",
		"project4D",
		"updateShellHalf",
		"updateShellElectron",
		"FrameAnimation",
	} {
		if !strings.Contains(fieldText, want) {
			t.Fatalf("TesseractField.qml missing %q", want)
		}
	}

	if strings.Contains(fieldText, "Canvas {") {
		t.Fatalf("TesseractField.qml should render on the GPU scene graph, not software Canvas")
	}

	rainBytes, err := os.ReadFile(filepath.Join(dir, "MatrixRain.qml"))
	if err != nil {
		t.Fatalf("read MatrixRain.qml: %v", err)
	}
	rainText := string(rainBytes)
	if !strings.Contains(rainText, "property real drive:") {
		t.Fatalf("MatrixRain.qml missing music drive property")
	}
	if strings.Contains(rainText, "Canvas {") {
		t.Fatalf("MatrixRain.qml should render on the GPU scene graph, not software Canvas")
	}
}

func TestInstallerUnifiesGPUOrreryAcrossSurfaces(t *testing.T) {
	homeDir, sourceBinary := installerHome(t)
	_ = runInstaller(t, homeDir, "", "from", sourceBinary)

	ssDir := filepath.Join(homeDir, ".config", "quickshell", "omarchy-screensaver")
	fieldBytes, err := os.ReadFile(filepath.Join(ssDir, "TesseractField.qml"))
	if err != nil {
		t.Fatalf("read screensaver TesseractField.qml: %v", err)
	}
	fieldText := string(fieldBytes)
	for _, want := range []string{"edgeBand", "wDist"} {
		if !strings.Contains(fieldText, want) {
			t.Fatalf("TesseractField.qml missing %q", want)
		}
	}
	if strings.Contains(fieldText, "id: nucleus") {
		t.Fatalf("TesseractField.qml must not render the central nucleus circle")
	}

	rainBytes, err := os.ReadFile(filepath.Join(ssDir, "MatrixRain.qml"))
	if err != nil {
		t.Fatalf("read screensaver MatrixRain.qml: %v", err)
	}
	rainText := string(rainBytes)

	for _, surface := range []string{"musica-underlay", "omarchy-launcher"} {
		sDir := filepath.Join(homeDir, ".config", "quickshell", surface)
		sField, err := os.ReadFile(filepath.Join(sDir, "TesseractField.qml"))
		if err != nil || string(sField) != fieldText {
			t.Fatalf("%s TesseractField.qml mismatch: %v", surface, err)
		}
		sRain, err := os.ReadFile(filepath.Join(sDir, "MatrixRain.qml"))
		if err != nil || string(sRain) != rainText {
			t.Fatalf("%s MatrixRain.qml mismatch: %v", surface, err)
		}
	}

	underlayShell, err := os.ReadFile(filepath.Join(homeDir, ".config", "quickshell", "musica-underlay", "shell.qml"))
	if err != nil || !strings.Contains(string(underlayShell), `source: "TesseractField.qml"`) {
		t.Fatalf("musica-underlay/shell.qml missing TesseractField.qml: %v", err)
	}
	if strings.Contains(string(underlayShell), "panel.covered") {
		t.Fatalf("musica-underlay/shell.qml must not suppress thump with panel.covered")
	}

	musicaCenter, err := os.ReadFile(filepath.Join(homeDir, ".config", "quickshell", "omarchy-launcher", "MusicaCenter.qml"))
	if err != nil || strings.Contains(string(musicaCenter), "TesseractField {") {
		t.Fatalf("MusicaCenter.qml must not spawn a duplicate TesseractField layer: %v", err)
	}

	launcherShell, err := os.ReadFile(filepath.Join(homeDir, ".config", "quickshell", "omarchy-launcher", "shell.qml"))
	if err != nil || strings.Contains(string(launcherShell), "MusicaNucleus") {
		t.Fatalf("omarchy-launcher/shell.qml must not render MusicaNucleus: %v", err)
	}
}

type powerStateOutput struct {
	OnAC       bool   `json:"on_ac"`
	Battery    *int   `json:"battery"`
	Status     string `json:"battery_status"`
	LowBattery bool   `json:"low_battery"`
}

func runPowerState(t *testing.T, script, powerDir, shaderHelper, stateDir string) powerStateOutput {
	t.Helper()
	cmd := exec.Command(script)
	cmd.Env = append(os.Environ(),
		"POWER_SUPPLY_DIR="+powerDir,
		"SHADER_HELPER="+shaderHelper,
		"SHADER_STATE_DIR="+stateDir,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("power-state.sh failed: %v\n%s", err, out)
	}
	var parsed powerStateOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("parse power-state.sh output %q: %v", out, err)
	}
	return parsed
}

func writePowerSupply(t *testing.T, dir, name string, files map[string]string) {
	t.Helper()
	sub := filepath.Join(dir, name)
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for k, v := range files {
		if err := os.WriteFile(filepath.Join(sub, k), []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPowerStateDetectsACAndTogglesLowBatteryRedShader(t *testing.T) {
	homeDir, sourceBinary := installerHome(t)
	_ = runInstaller(t, homeDir, "", "from", sourceBinary)

	script := filepath.Join(homeDir, ".config", "quickshell", "omarchy-bar", "power-state.sh")
	powerDir := t.TempDir()
	stateDir := t.TempDir()
	curShaderFile := filepath.Join(stateDir, "current")
	shaderLog := filepath.Join(stateDir, "shader.log")
	shaderHelper := filepath.Join(t.TempDir(), "apply-screen-shader.sh")
	helperBody := "#!/usr/bin/env bash\nset -euo pipefail\ncase \"${1:-}\" in\n  current) cat \"" + curShaderFile + "\" 2>/dev/null || echo off ;;\n  apply) echo \"${2:-off}\" > \"" + curShaderFile + "\"; echo \"apply:${2:-off}\" >> \"" + shaderLog + "\" ;;\nesac\n"
	writeExecutable(t, shaderHelper, helperBody)

	// Desktop host (no battery): on AC, never low battery.
	got := runPowerState(t, script, powerDir, shaderHelper, stateDir)
	if !got.OnAC || got.LowBattery || got.Battery != nil {
		t.Fatalf("desktop power state = %+v", got)
	}

	// Laptop plugged into AC at 100%.
	writePowerSupply(t, powerDir, "AC", map[string]string{"type": "Mains", "online": "1"})
	writePowerSupply(t, powerDir, "BAT0", map[string]string{"type": "Battery", "capacity": "100", "status": "Not charging"})
	got = runPowerState(t, script, powerDir, shaderHelper, stateDir)
	if !got.OnAC || got.LowBattery || got.Battery == nil || *got.Battery != 100 {
		t.Fatalf("AC laptop power state = %+v", got)
	}

	// Laptop unplugged at 50%: on_ac false, shader untouched.
	writePowerSupply(t, powerDir, "AC", map[string]string{"type": "Mains", "online": "0"})
	writePowerSupply(t, powerDir, "BAT0", map[string]string{"type": "Battery", "capacity": "50", "status": "Discharging"})
	got = runPowerState(t, script, powerDir, shaderHelper, stateDir)
	if got.OnAC || got.LowBattery {
		t.Fatalf("unplugged 50%% state = %+v", got)
	}
	if _, err := os.Stat(shaderLog); !os.IsNotExist(err) {
		t.Fatalf("shader should not run at 50%%")
	}

	// Battery drops to 10%: red shader activates and marker is written.
	writePowerSupply(t, powerDir, "BAT0", map[string]string{"type": "Battery", "capacity": "10", "status": "Discharging"})
	got = runPowerState(t, script, powerDir, shaderHelper, stateDir)
	if got.OnAC || !got.LowBattery {
		t.Fatalf("low battery state = %+v", got)
	}
	if cur, _ := os.ReadFile(curShaderFile); strings.TrimSpace(string(cur)) != "red" {
		t.Fatalf("current shader = %q, want red", cur)
	}
	if _, err := os.Stat(filepath.Join(stateDir, "low-battery-red-shader")); err != nil {
		t.Fatalf("missing low-battery-red-shader marker: %v", err)
	}

	// Battery recovers to 11% on AC: marker removed and prior shader (off) restored.
	writePowerSupply(t, powerDir, "AC", map[string]string{"type": "Mains", "online": "1"})
	writePowerSupply(t, powerDir, "BAT0", map[string]string{"type": "Battery", "capacity": "11", "status": "Charging"})
	got = runPowerState(t, script, powerDir, shaderHelper, stateDir)
	if !got.OnAC || got.LowBattery {
		t.Fatalf("recovered state = %+v", got)
	}
	if cur, _ := os.ReadFile(curShaderFile); strings.TrimSpace(string(cur)) != "off" {
		t.Fatalf("restored shader = %q, want off", cur)
	}
	if _, err := os.Stat(filepath.Join(stateDir, "low-battery-red-shader")); !os.IsNotExist(err) {
		t.Fatalf("low-battery-red-shader marker still exists")
	}
}

func TestACGatedAnimationsTabbedAppsAndMusicaRadial(t *testing.T) {
	homeDir, sourceBinary := installerHome(t)
	_ = runInstaller(t, homeDir, "", "from", sourceBinary)

	underlay, err := os.ReadFile(filepath.Join(homeDir, ".config", "quickshell", "musica-underlay", "shell.qml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"property bool onAC", "property bool powersaver", "property bool animationsEnabled", "visible: root.animationsEnabled", "animating: root.animationsEnabled", "active: root.animationsEnabled", "function refresh(): string", "power-state.sh"} {
		if !strings.Contains(string(underlay), want) {
			t.Fatalf("musica-underlay/shell.qml missing %q", want)
		}
	}

	ss, err := os.ReadFile(filepath.Join(homeDir, ".config", "quickshell", "omarchy-screensaver", "shell.qml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"property bool onAC", "property bool powersaver", "property bool animationsEnabled", "animating: root.animationsEnabled", "running: surface.visible && root.animationsEnabled"} {
		if !strings.Contains(string(ss), want) {
			t.Fatalf("omarchy-screensaver/shell.qml missing %q", want)
		}
	}

	launcher, err := os.ReadFile(filepath.Join(homeDir, ".config", "quickshell", "omarchy-launcher", "shell.qml"))
	if err != nil {
		t.Fatal(err)
	}
	launcherText := string(launcher)
	for _, want := range []string{`centers: ["tmux", "apps", "musica", "slack"]`, "id: centerTabs", "function centerTabStep(event)", "event.key === Qt.Key_H", "event.key === Qt.Key_L", "root.musicaCenter.orbitRadius = panel.orbitRadius"} {
		if !strings.Contains(launcherText, want) {
			t.Fatalf("omarchy-launcher/shell.qml missing %q", want)
		}
	}
	if strings.Contains(launcherText, "if (event.key === Qt.Key_A)") {
		t.Fatalf("omarchy-launcher/shell.qml still binds Key_A in modeForKey")
	}

	musicaCenter, err := os.ReadFile(filepath.Join(homeDir, ".config", "quickshell", "omarchy-launcher", "MusicaCenter.qml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"id: radialStage", "RingField {", "OrbitTile {", "effectiveOrbitRadius", "effectiveTileSize", "id: progressArc", "displayProgress", "id: playbackReadout", "readonly property bool dialShown: !center.downloadsShown && center.frame !== null"} {
		if !strings.Contains(string(musicaCenter), want) {
			t.Fatalf("MusicaCenter.qml missing %q", want)
		}
	}
	if strings.Contains(string(musicaCenter), "TesseractField {") {
		t.Fatalf("MusicaCenter.qml must rely on background musica-underlay instead of spawning TesseractField")
	}

	tesseractLua, err := os.ReadFile(filepath.Join(homeDir, ".config", "hypr", "tesseract.lua"))
	if err != nil || !strings.Contains(string(tesseractLua), `hl.unbind("SUPER + A")`) {
		t.Fatalf("tesseract.lua missing SUPER + A unbind: %v\n%s", err, tesseractLua)
	}
}
