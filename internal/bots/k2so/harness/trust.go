package harness

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// trustGrokFolder records folder in Grok's folder-trust store. The launcher
// writes it before Grok starts, so Grok starts in the worktree without
// asking.
func trustGrokFolder(home, folder string) error {
	return trustGrokFolderIn(filepath.Join(home, ".grok"), folder)
}

func trustGrokFolderIn(grokDir, folder string) error {
	if !filepath.IsAbs(folder) {
		return fmt.Errorf("%s is not an absolute path", folder)
	}
	if err := os.MkdirAll(grokDir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(grokDir, "trusted_folders.toml")
	body, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	header := "[folders." + tomlBasic(folder) + "]"
	if strings.Contains(string(body), header) {
		return nil
	}
	var b strings.Builder
	if len(body) > 0 && !strings.HasSuffix(string(body), "\n") {
		b.WriteByte('\n')
	}
	if len(body) > 0 {
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "%s\ntrusted = true\ndecided_at = %d\n", header, time.Now().Unix())
	next := append(append([]byte{}, body...), b.String()...)
	return writeTrust(path, next)
}

// trustClaudeFolder records folder as trusted in Claude Code's state file
// ($CLAUDE_CONFIG_DIR/.claude.json when configDir is set, else ~/.claude.json),
// preserving all existing keys, so Claude starts without a trust prompt.
func trustClaudeFolder(home, configDir, folder string) error {
	if !filepath.IsAbs(folder) {
		return fmt.Errorf("%s is not an absolute path", folder)
	}
	path := filepath.Join(home, ".claude.json")
	if configDir != "" {
		path = filepath.Join(configDir, ".claude.json")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	root := map[string]any{}
	body, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &root); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
	}
	projects, ok := root["projects"].(map[string]any)
	if !ok || projects == nil {
		projects = map[string]any{}
		root["projects"] = projects
	}
	entry, ok := projects[folder].(map[string]any)
	if !ok || entry == nil {
		entry = map[string]any{}
		projects[folder] = entry
	}
	if accepted, ok := entry["hasTrustDialogAccepted"].(bool); ok && accepted {
		return nil
	}
	entry["hasTrustDialogAccepted"] = true
	next, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	next = append(next, '\n')
	return writeTrust(path, next)
}

// trustAgyFolder records folder in Antigravity CLI's trustedWorkspaces list
// in ~/.gemini/antigravity-cli/settings.json, preserving all existing keys,
// so agy opens or resumes the worktree without a workspace trust prompt even
// when launched directly outside k2so.
func trustAgyFolder(home, folder string) error {
	if !filepath.IsAbs(folder) {
		return fmt.Errorf("%s is not an absolute path", folder)
	}
	folder = filepath.Clean(folder)
	path := filepath.Join(agyStateDir(home), "settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	root := map[string]any{}
	body, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &root); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
	}
	existing, _ := root["trustedWorkspaces"].([]any)
	for _, item := range existing {
		if s, ok := item.(string); ok && filepath.Clean(s) == folder {
			return nil
		}
	}
	root["trustedWorkspaces"] = append(existing, folder)
	next, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	next = append(next, '\n')
	return writeTrust(path, next)
}

func agyInstalled(home string) bool {
	info, err := os.Stat(agyStateDir(home))
	return err == nil && info.IsDir()
}

// trustAgentFolders records dirs in the agent's host-side trust store before
// launch. It persists trust for grok, claude, and agy (including any harness
// worktree when agy is installed on the host so switching to agy in that
// worktree never prompts). codex and agy also receive session-scoped CLI
// overrides via agentTrustArgs.
func (b *Broker) trustAgentFolders(agent string, dirs []string) error {
	paths := expandTrustPaths(dirs)
	switch agent {
	case "grok":
		env := withAccount("grok", b.Env)
		grokDir := or(envValue(env, "GROK_HOME"), filepath.Join(b.Host.Home, ".grok"))
		for _, p := range paths {
			if err := trustGrokFolderIn(grokDir, p); err != nil {
				return err
			}
		}
	case "claude":
		env := withAccount("claude", b.Env)
		configDir := envValue(env, "CLAUDE_CONFIG_DIR")
		for _, p := range paths {
			if err := trustClaudeFolder(b.Host.Home, configDir, p); err != nil {
				return err
			}
		}
	}
	if agent == "agy" || agyInstalled(b.Host.Home) {
		for _, p := range paths {
			if err := trustAgyFolder(b.Host.Home, p); err != nil {
				return err
			}
		}
	}
	return nil
}

// agentTrustArgs prepends session-scoped workspace-trust CLI flags for agents
// whose config files are locked read-only (codex and agy). When profile.Binary
// is overridden to a different executable (such as /bin/sh in tests), args are
// returned unchanged.
func agentTrustArgs(profile Profile, home string, dirs []string, args []string) []string {
	if filepath.Base(profile.Binary) != profile.Name {
		return args
	}
	switch profile.Name {
	case "agy":
		return agyTrustArgs(home, dirs, args)
	case "codex":
		return codexTrustArgs(dirs, args)
	default:
		return args
	}
}

func codexTrustArgs(dirs []string, args []string) []string {
	paths := expandTrustPaths(dirs)
	if len(paths) == 0 {
		return args
	}
	out := make([]string, 0, len(args)+2*len(paths))
	for _, p := range paths {
		out = append(out, "-c", "projects."+tomlBasic(p)+`.trust_level="trusted"`)
	}
	return append(out, args...)
}

func expandTrustPaths(dirs []string) []string {
	var out []string
	for _, d := range dirs {
		out = appendUniquePath(out, d)
		if real, err := filepath.EvalSymlinks(d); err == nil {
			out = appendUniquePath(out, real)
		}
	}
	return out
}

func writeTrust(path string, body []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".trusted_folders.*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(name)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(body); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	ok = true
	return nil
}

// tomlBasic quotes s as a TOML basic string.
func tomlBasic(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\', '"':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}