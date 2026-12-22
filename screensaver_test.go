package tesseract_test

import (
	"os"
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

	musicaCenter, err := os.ReadFile(filepath.Join(homeDir, ".config", "quickshell", "omarchy-launcher", "MusicaCenter.qml"))
	if err != nil || !strings.Contains(string(musicaCenter), "TesseractField {") || !strings.Contains(string(musicaCenter), "refSide: center.refSide") {
		t.Fatalf("MusicaCenter.qml missing aligned TesseractField: %v", err)
	}

	launcherShell, err := os.ReadFile(filepath.Join(homeDir, ".config", "quickshell", "omarchy-launcher", "shell.qml"))
	if err != nil || strings.Contains(string(launcherShell), "MusicaNucleus") {
		t.Fatalf("omarchy-launcher/shell.qml must not render MusicaNucleus: %v", err)
	}
}
