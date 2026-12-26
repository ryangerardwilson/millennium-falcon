package desk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/gmail/internal/errs"
	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

const (
	gmailServiceUnit = "mf-gmail.service"
	gmailTimerUnit   = "mf-gmail.timer"
)

func (e Env) timer(params []string) (int, error) {
	if len(params) != 1 || !word(params[0], "install", "disable", "status") {
		return 0, errs.Usage("Use: mf r2d2 gmail timer install|disable|status")
	}
	switch params[0] {
	case "install":
		return e.installTimer()
	case "disable":
		return e.disableTimer()
	default:
		return e.timerStatus()
	}
}

func (e Env) loadBackgroundConfig() (coreconfig.GmailBackgroundConfig, error) {
	layout := paths.Resolve(e.home())
	cfg, err := coreconfig.LoadR2D2(layout)
	if err != nil {
		return coreconfig.GmailBackgroundConfig{}, err
	}
	_, _, _, _, mode := cfg.Gmail.Background.Effective()
	if mode != "spam_clean" && mode != "tidy" {
		return coreconfig.GmailBackgroundConfig{}, errs.Usage("invalid gmail.background.mode %q (want spam_clean or tidy)", mode)
	}
	return cfg.Gmail.Background, nil
}

func (e Env) cleanupLegacyTimer() {
	_, _ = e.systemctlLoose("disable", "--now", "gmail.timer", "gmail.service")
	dir := filepath.Join(e.home(), ".config", "systemd", "user")
	_ = os.Remove(filepath.Join(dir, "gmail.timer"))
	_ = os.Remove(filepath.Join(dir, "gmail.service"))
}

func (e Env) installTimer() (int, error) {
	bg, err := e.loadBackgroundConfig()
	if err != nil {
		return 0, err
	}
	if err := e.writeTimerUnits(bg); err != nil {
		return 0, err
	}
	e.cleanupLegacyTimer()
	if _, err := e.systemctl("daemon-reload"); err != nil {
		return 0, err
	}
	enabled, interval, onCalendar, _, mode := bg.Effective()
	if !enabled {
		_, _ = e.systemctlLoose("disable", "--now", gmailTimerUnit)
		fmt.Fprintln(e.Stdout, "timer disabled by config: "+gmailTimerUnit)
		return 0, nil
	}
	if _, err := e.systemctl("enable", gmailTimerUnit); err != nil {
		return 0, err
	}
	if _, err := e.systemctl("restart", gmailTimerUnit); err != nil {
		return 0, err
	}
	sched := interval
	if onCalendar != "" {
		sched = onCalendar
	}
	fmt.Fprintf(e.Stdout, "timer enabled: %s (mode=%s schedule=%s)\n", gmailTimerUnit, mode, sched)
	return 0, nil
}

func (e Env) disableTimer() (int, error) {
	e.cleanupLegacyTimer()
	if _, err := e.systemctl("disable", "--now", gmailTimerUnit); err != nil {
		return 0, err
	}
	fmt.Fprintln(e.Stdout, "timer disabled: "+gmailTimerUnit)
	return 0, nil
}

func (e Env) timerStatus() (int, error) {
	out, err := e.systemctl("status", gmailTimerUnit)
	if err != nil {
		return 0, err
	}
	fmt.Fprintln(e.Stdout, strings.TrimSpace(out))
	return 0, nil
}

func (e Env) timerState() string {
	out, err := e.systemctlLoose("is-active", gmailTimerUnit)
	if err != nil || strings.TrimSpace(out) == "" {
		return "unknown"
	}
	return strings.TrimSpace(out)
}

func (e Env) systemctl(args ...string) (string, error) {
	out, err := e.runSystemctl(args)
	if err != nil {
		msg := strings.TrimSpace(out)
		if msg == "" {
			msg = err.Error()
		}
		return out, &errs.Systemctl{Msg: msg}
	}
	return out, nil
}

func (e Env) systemctlLoose(args ...string) (string, error) {
	out, _ := e.runSystemctl(args)
	return out, nil
}

func (e Env) runSystemctl(args []string) (string, error) {
	if e.Systemctl == nil {
		return "", errors.New("systemctl is not available")
	}
	return e.Systemctl(args)
}

func (e Env) writeTimerUnits(bg coreconfig.GmailBackgroundConfig) error {
	dir := filepath.Join(e.home(), ".config", "systemd", "user")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	_, interval, onCalendar, bootDelay, mode := bg.Effective()
	bin := e.c3poBin()
	execLine := gmailRun(bin, mode)
	service := strings.Join([]string{
		"[Unit]",
		"Description=Millennium Falcon Gmail background cleaner",
		"After=network-online.target",
		"",
		"[Service]",
		"Type=oneshot",
		"ExecStart=" + execLine,
		"",
	}, "\n")

	timerLines := []string{
		"[Unit]",
		"Description=Run Millennium Falcon Gmail background cleaner",
		"",
		"[Timer]",
	}
	if strings.TrimSpace(onCalendar) != "" {
		timerLines = append(timerLines, "OnCalendar="+strings.TrimSpace(onCalendar))
	} else {
		timerLines = append(timerLines,
			"OnBootSec="+bootDelay,
			"OnActiveSec="+bootDelay,
			"OnUnitActiveSec="+interval,
		)
	}
	timerLines = append(timerLines,
		"Persistent=true",
		"Unit="+gmailServiceUnit,
		"",
		"[Install]",
		"WantedBy=timers.target",
		"",
	)
	timer := strings.Join(timerLines, "\n")
	if err := os.WriteFile(filepath.Join(dir, gmailServiceUnit), []byte(service), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, gmailTimerUnit), []byte(timer), 0o644)
}

func gmailRun(bin, mode string) string {
	sub := "spam clean"
	if mode == "tidy" {
		sub = "tidy"
	}
	if filepath.Base(bin) == "mf" {
		return shellQuote(bin) + " r2d2 gmail " + sub
	}
	return shellQuote(bin) + " gmail " + sub
}

func (e Env) c3poBin() string {
	if e.C3po != "" {
		return e.C3po
	}
	return "mf"
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if !strings.ContainsAny(s, " \t\n'\"\\$`!*?[]{}();&|<>") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"") + "'"
}
