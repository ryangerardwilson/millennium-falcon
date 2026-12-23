package memory

import (
	"crypto/sha256"
	"encoding/hex"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const GlobalScope = "global"

var slugUnsafe = regexp.MustCompile(`[^a-z0-9-]+`)

// ResolveWorkspaceScope maps any directory inside a git repo (including worktrees
// and separate clones) to a canonical scope path "workspaces/<slug>-<hash>".
// Outside a git repo, it returns "" unless allowNonGit is true.
func ResolveWorkspaceScope(dir string) string {
	if strings.TrimSpace(dir) == "" {
		return ""
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	commonDir, ok := gitOutput(abs, "rev-parse", "--git-common-dir")
	if !ok {
		return ""
	}
	if !filepath.IsAbs(commonDir) {
		commonDir = filepath.Join(abs, commonDir)
	}
	commonDir = filepath.Clean(commonDir)
	repoRoot := repoRootFromCommon(abs, commonDir)
	slug := slugify(repoDisplayName(abs, repoRoot))
	identity := canonicalGitIdentity(abs, commonDir, repoRoot)
	return "workspaces/" + slug + "-" + shortHash(identity)
}

func repoRootFromCommon(abs, commonDir string) string {
	if filepath.Base(commonDir) == ".git" {
		return filepath.Dir(commonDir)
	}
	if top, ok := gitOutput(abs, "rev-parse", "--show-toplevel"); ok {
		return top
	}
	return abs
}

func repoDisplayName(abs, repoRoot string) string {
	if remote, ok := gitOutput(abs, "config", "--get", "remote.origin.url"); ok {
		if name := repoNameFromURL(remote); name != "" {
			return name
		}
	}
	return filepath.Base(repoRoot)
}

func canonicalGitIdentity(abs, commonDir, repoRoot string) string {
	if remote, ok := gitOutput(abs, "config", "--get", "remote.origin.url"); ok {
		return normalizeGitURL(remote)
	}
	if roots, ok := gitOutput(abs, "rev-list", "--max-parents=0", "HEAD"); ok {
		first := strings.TrimSpace(strings.Split(roots, "\n")[0])
		if first != "" {
			return "root-commit:" + first
		}
	}
	return "path:" + repoRoot
}

func normalizeGitURL(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimSuffix(s, ".git")
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "ssh://")
	if strings.HasPrefix(s, "git@") {
		s = strings.TrimPrefix(s, "git@")
		s = strings.Replace(s, ":", "/", 1)
	}
	return strings.ToLower(strings.TrimRight(s, "/"))
}

func repoNameFromURL(raw string) string {
	norm := normalizeGitURL(raw)
	parts := strings.Split(norm, "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", "-")
	s = slugUnsafe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "workspace"
	}
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	return s
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:4])
}

func gitOutput(dir string, args ...string) (string, bool) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	trimmed := strings.TrimSpace(string(out))
	return trimmed, trimmed != ""
}
