package release

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

const (
	// ServiceUnit is the systemd user service for daily C-3PO release notes.
	ServiceUnit = "mf-c3po-releases.service"
	// TimerUnit is the systemd user timer firing hourly until published (configurable).
	TimerUnit = "mf-c3po-releases.timer"
)

// SystemctlRunner executes systemctl --user commands (injectable for tests).
type SystemctlRunner func(args []string) (string, error)

// DefaultSystemctl executes systemctl --user against the host session.
func DefaultSystemctl(args []string) (string, error) {
	cmd := exec.Command("systemctl", append([]string{"--user"}, args...)...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// InstallTimer writes mf-c3po-releases.{service,timer} and enables or disables
// the timer according to cfg.ReleaseNotes.
func InstallTimer(layout paths.Layout, cfg coreconfig.C3POReleaseNotesConfig, mfBin string, run SystemctlRunner) (string, error) {
	eff := cfg.Effective()
	if err := writeTimerUnits(layout, eff, mfBin); err != nil {
		return "", err
	}
	if run == nil {
		run = DefaultSystemctl
	}
	if out, err := run([]string{"daemon-reload"}); err != nil {
		return "", fmt.Errorf("systemctl daemon-reload: %s", strings.TrimSpace(out))
	}
	if !eff.IsEnabled() {
		_, _ = run([]string{"disable", "--now", TimerUnit})
		return "timer disabled by config: " + TimerUnit, nil
	}
	if out, err := run([]string{"enable", TimerUnit}); err != nil {
		return "", fmt.Errorf("systemctl enable %s: %s", TimerUnit, strings.TrimSpace(out))
	}
	if out, err := run([]string{"restart", TimerUnit}); err != nil {
		return "", fmt.Errorf("systemctl restart %s: %s", TimerUnit, strings.TrimSpace(out))
	}
	return fmt.Sprintf("timer enabled: %s (schedule=%s worker=%s mode=%s)", TimerUnit, eff.Schedule, eff.Worker.Cmd, eff.PublishMode), nil
}

// DisableTimer stops and disables mf-c3po-releases.timer.
func DisableTimer(run SystemctlRunner) (string, error) {
	if run == nil {
		run = DefaultSystemctl
	}
	if out, err := run([]string{"disable", "--now", TimerUnit}); err != nil {
		return "", fmt.Errorf("systemctl disable %s: %s", TimerUnit, strings.TrimSpace(out))
	}
	return "timer disabled: " + TimerUnit, nil
}

// TimerStatus prints systemctl --user status for mf-c3po-releases.timer.
func TimerStatus(run SystemctlRunner) (string, error) {
	if run == nil {
		run = DefaultSystemctl
	}
	out, err := run([]string{"status", TimerUnit})
	if err != nil {
		return strings.TrimSpace(out), fmt.Errorf("%s", strings.TrimSpace(out))
	}
	return strings.TrimSpace(out), nil
}

func writeTimerUnits(layout paths.Layout, eff coreconfig.C3POReleaseNotesConfig, mfBin string) error {
	dir := filepath.Join(layout.Home, ".config", "systemd", "user")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	bin := strings.TrimSpace(mfBin)
	if bin == "" {
		bin = filepath.Join(layout.Home, ".mf", "bin", "mf")
	}
	service := strings.Join([]string{
		"[Unit]",
		"Description=Millennium Falcon C-3PO daily release notes publisher",
		"After=network-online.target",
		"",
		"[Service]",
		"Type=oneshot",
		"ExecStart=" + bin + " c3po release run",
		"",
	}, "\n")
	timer := strings.Join([]string{
		"[Unit]",
		"Description=Run Millennium Falcon C-3PO daily release notes at " + eff.Schedule,
		"",
		"[Timer]",
		"OnCalendar=" + eff.Schedule,
		"Persistent=true",
		"Unit=" + ServiceUnit,
		"",
		"[Install]",
		"WantedBy=timers.target",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(dir, ServiceUnit), []byte(service), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, TimerUnit), []byte(timer), 0o644)
}
