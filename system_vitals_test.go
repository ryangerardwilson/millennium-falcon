package tesseract_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type vitalsPayload struct {
	OK  bool `json:"ok"`
	CPU struct {
		OK          bool    `json:"ok"`
		Percent     int     `json:"percent"`
		ActiveCores float64 `json:"active_cores"`
		Cores       int     `json:"cores"`
		FreqGHz     float64 `json:"freq_ghz"`
		Detail      string  `json:"detail"`
	} `json:"cpu"`
	Memory struct {
		OK       bool    `json:"ok"`
		Percent  int     `json:"percent"`
		UsedGiB  float64 `json:"used_gib"`
		TotalGiB float64 `json:"total_gib"`
		Detail   string  `json:"detail"`
	} `json:"memory"`
	Disk struct {
		OK       bool    `json:"ok"`
		Percent  int     `json:"percent"`
		UsedGiB  float64 `json:"used_gib"`
		TotalGiB float64 `json:"total_gib"`
		Detail   string  `json:"detail"`
	} `json:"disk"`
	Battery struct {
		OK       bool    `json:"ok"`
		Present  bool    `json:"present"`
		Percent  int     `json:"percent"`
		Status   string  `json:"status"`
		WhNow    float64 `json:"wh_now"`
		WhFull   float64 `json:"wh_full"`
		Watts    float64 `json:"watts"`
		StateTag string  `json:"state_tag"`
		Detail   string  `json:"detail"`
	} `json:"battery"`
}

func runVitalsCollector(t *testing.T, procRoot, sysRoot, diskPath, stateFile string) vitalsPayload {
	t.Helper()
	script, err := filepath.Abs("desktop/quickshell/omarchy-launcher/system-vitals.py")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", script)
	cmd.Env = append(os.Environ(),
		"VITALS_PROC_ROOT="+procRoot,
		"VITALS_SYS_ROOT="+sysRoot,
		"VITALS_DISK_PATH="+diskPath,
		"VITALS_STATE_FILE="+stateFile,
		"VITALS_SAMPLE_SEC=0",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("system-vitals.py failed: %v\n%s", err, out)
	}
	var payload vitalsPayload
	if err := json.Unmarshal(out, &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out)
	}
	return payload
}

func writeFixtureFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSystemVitalsCollectorWithChargeBattery(t *testing.T) {
	tmp := t.TempDir()
	procRoot := filepath.Join(tmp, "proc")
	sysRoot := filepath.Join(tmp, "sys")
	stateFile := filepath.Join(tmp, "cpu.state")

	// Previous total=1000, idle=800 -> current total=2000, idle=1550 => busy=250/1000 = 25% of 8 cores = 2.0C.
	writeFixtureFile(t, stateFile, "1000 800\n")
	writeFixtureFile(t, filepath.Join(procRoot, "stat"), strings.Join([]string{
		"cpu  300 0 150 1500 50 0 0 0 0 0",
		"cpu0 1 0 1 1 0 0 0 0",
		"cpu1 1 0 1 1 0 0 0 0",
		"cpu2 1 0 1 1 0 0 0 0",
		"cpu3 1 0 1 1 0 0 0 0",
		"cpu4 1 0 1 1 0 0 0 0",
		"cpu5 1 0 1 1 0 0 0 0",
		"cpu6 1 0 1 1 0 0 0 0",
		"cpu7 1 0 1 1 0 0 0 0",
	}, "\n")+"\n")
	writeFixtureFile(t, filepath.Join(procRoot, "loadavg"), "1.75 1.50 1.25 1/400 1234\n")
	writeFixtureFile(t, filepath.Join(procRoot, "meminfo"), "MemTotal:       33554432 kB\nMemAvailable:   25165824 kB\n")
	writeFixtureFile(t, filepath.Join(sysRoot, "devices/system/cpu/cpu0/cpufreq/scaling_cur_freq"), "2400000\n")
	writeFixtureFile(t, filepath.Join(sysRoot, "devices/system/cpu/cpu1/cpufreq/scaling_cur_freq"), "2600000\n")
	writeFixtureFile(t, filepath.Join(sysRoot, "class/power_supply/BAT0/capacity"), "62\n")
	writeFixtureFile(t, filepath.Join(sysRoot, "class/power_supply/BAT0/status"), "Discharging\n")
	writeFixtureFile(t, filepath.Join(sysRoot, "class/power_supply/BAT0/charge_now"), "2000000\n")
	writeFixtureFile(t, filepath.Join(sysRoot, "class/power_supply/BAT0/charge_full"), "3200000\n")
	writeFixtureFile(t, filepath.Join(sysRoot, "class/power_supply/BAT0/voltage_min_design"), "15000000\n")
	writeFixtureFile(t, filepath.Join(sysRoot, "class/power_supply/BAT0/voltage_now"), "15000000\n")
	writeFixtureFile(t, filepath.Join(sysRoot, "class/power_supply/BAT0/current_now"), "800000\n")

	got := runVitalsCollector(t, procRoot, sysRoot, tmp, stateFile)
	if !got.OK || !got.CPU.OK || !got.Memory.OK || !got.Disk.OK || !got.Battery.OK || !got.Battery.Present {
		t.Fatalf("expected all metrics ok, got %+v", got)
	}
	if got.CPU.Percent != 25 || got.CPU.Cores != 8 || got.CPU.Detail != "2.0 / 8C · 2.50 GHz" {
		t.Fatalf("unexpected cpu: %+v", got.CPU)
	}
	if got.Memory.Percent != 25 || got.Memory.Detail != "8.0 / 32.0 GiB" {
		t.Fatalf("unexpected memory: %+v", got.Memory)
	}
	if got.Disk.TotalGiB <= 0 || got.Disk.Detail == "" {
		t.Fatalf("unexpected disk: %+v", got.Disk)
	}
	if got.Battery.Percent != 62 || got.Battery.Detail != "30.0 / 48.0 Wh · -12.0W" {
		t.Fatalf("unexpected battery: %+v", got.Battery)
	}
}

func TestSystemVitalsCollectorWithEnergyBatteryAndNoBattery(t *testing.T) {
	tmp := t.TempDir()
	procRoot := filepath.Join(tmp, "proc")
	sysEnergy := filepath.Join(tmp, "sys-energy")
	sysDesktop := filepath.Join(tmp, "sys-desktop")
	stateFile := filepath.Join(tmp, "cpu.state")

	writeFixtureFile(t, stateFile, "100 50\n")
	writeFixtureFile(t, filepath.Join(procRoot, "stat"), "cpu  150 0 0 50 0 0 0 0\ncpu0 1 0 0 1 0 0 0 0\ncpu1 1 0 0 1 0 0 0 0\n")
	writeFixtureFile(t, filepath.Join(procRoot, "meminfo"), "MemTotal:       16777216 kB\nMemAvailable:    8388608 kB\n")
	writeFixtureFile(t, filepath.Join(sysEnergy, "class/power_supply/BAT0/capacity"), "80\n")
	writeFixtureFile(t, filepath.Join(sysEnergy, "class/power_supply/BAT0/status"), "Charging\n")
	writeFixtureFile(t, filepath.Join(sysEnergy, "class/power_supply/BAT0/energy_now"), "40000000\n")
	writeFixtureFile(t, filepath.Join(sysEnergy, "class/power_supply/BAT0/energy_full"), "50000000\n")
	writeFixtureFile(t, filepath.Join(sysEnergy, "class/power_supply/BAT0/power_now"), "22500000\n")

	energy := runVitalsCollector(t, procRoot, sysEnergy, tmp, stateFile)
	if !energy.Battery.Present || energy.Battery.Detail != "40.0 / 50.0 Wh · +22.5W" {
		t.Fatalf("unexpected energy battery: %+v", energy.Battery)
	}

	desktop := runVitalsCollector(t, procRoot, sysDesktop, tmp, stateFile)
	if !desktop.OK || !desktop.CPU.OK || !desktop.Memory.OK || !desktop.Disk.OK {
		t.Fatalf("expected non-battery metrics ok on desktop: %+v", desktop)
	}
	if desktop.Battery.Present || desktop.Battery.OK || desktop.Battery.Detail != "NO BATTERY" {
		t.Fatalf("unexpected desktop battery: %+v", desktop.Battery)
	}
}

func TestInstallerInstallsSystemVitalsWidget(t *testing.T) {
	homeDir, sourceBinary := installerHome(t)
	_ = runInstaller(t, homeDir, "", "from", sourceBinary)

	launcherDir := filepath.Join(homeDir, ".config", "quickshell", "omarchy-launcher")
	qmlBytes, err := os.ReadFile(filepath.Join(launcherDir, "SystemVitals.qml"))
	if err != nil {
		t.Fatalf("missing installed SystemVitals.qml: %v", err)
	}
	qmlText := string(qmlBytes)
	if !strings.Contains(qmlText, `"Cpu"`) || !strings.Contains(qmlText, `Font.SmallCaps`) {
		t.Fatalf("SystemVitals.qml missing WorldClock-style metric columns")
	}
	if strings.Contains(qmlText, "border.width") || strings.Contains(qmlText, "border.color") {
		t.Fatalf("SystemVitals.qml must not render an outer border")
	}

	scriptPath := filepath.Join(launcherDir, "system-vitals.py")
	info, err := os.Stat(scriptPath)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("system-vitals.py mode = %v %v", info, err)
	}

	shellBytes, err := os.ReadFile(filepath.Join(launcherDir, "shell.qml"))
	if err != nil {
		t.Fatalf("missing installed shell.qml: %v", err)
	}
	shellText := string(shellBytes)
	if !strings.Contains(shellText, "SystemVitals {") || !strings.Contains(shellText, "anchors.bottom: slackNotifications.top") {
		t.Fatalf("shell.qml does not anchor SystemVitals above slackNotifications")
	}
}
