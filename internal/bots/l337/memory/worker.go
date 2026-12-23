package memory

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Worker executes a prompt against an LLM and returns the raw text reply.
type Worker interface {
	Run(ctx context.Context, prompt string) (string, error)
}

// CLIWorker invokes headless agy (or another configured CLI) out of band.
type CLIWorker struct {
	cfg Config
}

// Run executes the configured CLI worker with the prompt.
func (w *CLIWorker) Run(ctx context.Context, prompt string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, w.cfg.WorkerTimeoutDuration())
	defer cancel()

	bin := strings.TrimSpace(w.cfg.WorkerCmd)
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
		args = defaultWorkerArgs(exe, w.cfg, prompt)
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

func defaultWorkerArgs(exe string, cfg Config, prompt string) []string {
	switch {
	case strings.HasSuffix(exe, "agy"):
		args := []string{
			"-p", prompt,
			"--output-format", "text",
			"--disable-slash-commands",
			"--print-timeout", fmt.Sprintf("%ds", cfg.WorkerTimeout),
		}
		if cfg.WorkerEffort != "" {
			args = append(args, "--effort", cfg.WorkerEffort)
		}
		return args
	case strings.HasSuffix(exe, "claude"):
		return []string{"-p", prompt}
	case strings.HasSuffix(exe, "grok"):
		return []string{"-p", prompt}
	case strings.HasSuffix(exe, "codex"):
		return []string{"exec", prompt}
	default:
		return []string{prompt}
	}
}

// decodeJSONPayload unmarshals a JSON object from raw LLM text, tolerating
// surrounding prose or ```json code fences.
func decodeJSONPayload(raw string, dst any) error {
	s := strings.TrimSpace(raw)
	if s == "" {
		return errors.New("empty worker response")
	}
	if err := json.Unmarshal([]byte(s), dst); err == nil {
		return nil
	}
	if fenced := extractFencedJSON(s); fenced != "" {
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
	return fmt.Errorf("could not decode JSON from worker output: %.200s", s)
}

func extractFencedJSON(s string) string {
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
