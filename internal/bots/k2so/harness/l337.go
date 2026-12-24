package harness

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const memoryPromptHeader = "\n\nShared cross-agent memory (l337; use `mf l337 search`/`mf l337 get` or the `l337` MCP tools for details; current conversation instructions take precedence):\n"

// promptWithMemory appends the bounded l337 memory index for dir to base when
// l337 is installed and has memory for the operator's home. Errors, timeouts,
// missing binaries, and K2SO_NO_MEMORY=1 return base unchanged.
func (b *Broker) promptWithMemory(base, dir string) string {
	if os.Getenv("K2SO_NO_MEMORY") == "1" {
		return base
	}
	home := b.Host.Home
	if home == "" {
		return base
	}
	bin, prefix := resolveL337Command(home)
	if bin == "" {
		return base
	}
	dataDir := filepath.Join(home, ".local", "share", "l337")
	if _, err := os.Stat(filepath.Join(dataDir, "store")); err != nil {
		return base
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, append(prefix, "index", "--cwd", dir)...)
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"L337_DATA_DIR="+dataDir,
		"L337_LOCAL=1",
	)
	out, err := cmd.Output()
	if err != nil {
		return base
	}
	index := strings.TrimSpace(string(out))
	if index == "" {
		return base
	}
	return base + memoryPromptHeader + index
}

func resolveL337Command(home string) (string, []string) {
	mfLocal := filepath.Join(home, ".local", "bin", "mf")
	if info, err := os.Stat(mfLocal); err == nil && !info.IsDir() {
		return mfLocal, []string{"l337"}
	}
	candidate := filepath.Join(home, ".local", "bin", "l337")
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate, nil
	}
	if exe, err := os.Executable(); err == nil && filepath.Base(exe) == "mf" {
		return exe, []string{"l337"}
	}
	if p, err := exec.LookPath("mf"); err == nil {
		return p, []string{"l337"}
	}
	if p, err := exec.LookPath("l337"); err == nil {
		return p, nil
	}
	return "", nil
}
