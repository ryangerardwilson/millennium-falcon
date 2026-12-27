package release

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
)

// Worker executes a prompt against the configured AI agent CLI and returns raw output.
type Worker interface {
	Run(ctx context.Context, prompt string) (string, error)
}

// CLIWorker invokes agy, claude, codex, grok, or a custom CLI command.
type CLIWorker struct {
	Cfg coreconfig.C3POWorkerConfig
}

// Run invokes the configured CLI agent with the prompt.
func (w *CLIWorker) Run(ctx context.Context, prompt string) (string, error) {
	timeout := time.Duration(w.Cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 300 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	bin := strings.TrimSpace(w.Cfg.Cmd)
	if bin == "" {
		bin = "agy"
	}
	parts := strings.Fields(bin)
	exe := parts[0]
	var args []string
	if len(parts) > 1 {
		args = append(args, parts[1:]...)
		args = append(args, prompt)
	} else {
		args = buildWorkerArgs(exe, w.Cfg, prompt)
	}

	cmd := exec.CommandContext(ctx, exe, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("worker %s failed: %w: %s", exe, err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

func buildWorkerArgs(exe string, cfg coreconfig.C3POWorkerConfig, prompt string) []string {
	timeoutSec := cfg.TimeoutSeconds
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	switch {
	case strings.HasSuffix(exe, "agy"):
		args := []string{
			"-p", prompt,
			"--output-format", "text",
			"--disable-slash-commands",
			"--print-timeout", fmt.Sprintf("%ds", timeoutSec),
		}
		if strings.TrimSpace(cfg.Effort) != "" {
			args = append(args, "--effort", strings.TrimSpace(cfg.Effort))
		}
		if strings.TrimSpace(cfg.Model) != "" {
			args = append(args, "--model", strings.TrimSpace(cfg.Model))
		}
		return args
	case strings.HasSuffix(exe, "claude"):
		args := []string{"-p", prompt}
		if strings.TrimSpace(cfg.Model) != "" {
			args = append(args, "--model", strings.TrimSpace(cfg.Model))
		}
		return args
	case strings.HasSuffix(exe, "grok"):
		return []string{"-p", prompt}
	case strings.HasSuffix(exe, "codex"):
		args := []string{"exec"}
		if strings.TrimSpace(cfg.Model) != "" {
			args = append(args, "--model", strings.TrimSpace(cfg.Model))
		}
		return append(args, prompt)
	default:
		return []string{prompt}
	}
}

// DecodeJSON parses a JSON object from raw agent output, tolerating prose or ```json fences.
func DecodeJSON(raw string, dst any) error {
	s := strings.TrimSpace(raw)
	if s == "" {
		return errors.New("empty worker response")
	}
	if err := json.Unmarshal([]byte(s), dst); err == nil {
		return nil
	}
	if fenced := extractFenced(s); fenced != "" {
		if err := json.Unmarshal([]byte(fenced), dst); err == nil {
			return nil
		}
	}
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start >= 0 && end > start {
		if err := json.Unmarshal([]byte(s[start:end+1]), dst); err == nil {
			return nil
		}
	}
	return fmt.Errorf("could not decode JSON from worker output: %.240s", s)
}

func extractFenced(s string) string {
	start := strings.Index(s, "```")
	if start < 0 {
		return ""
	}
	rest := s[start+3:]
	if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
		rest = rest[nl+1:]
	}
	end := strings.Index(rest, "```")
	if end < 0 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}
