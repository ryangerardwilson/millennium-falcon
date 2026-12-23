package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// SecretFinding identifies one file under ~/.mf/config/ that appears to hold a
// secret and therefore must be moved to ~/.mf/secrets/ or nebula crypt.
type SecretFinding struct {
	Path   string
	Reason string
}

type secretPattern struct {
	reason string
	re     *regexp.Regexp
}

var secretPatterns = []secretPattern{
	{reason: "PEM private key", re: regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)},
	{reason: "Slack token", re: regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}`)},
	{reason: "GitHub token", re: regexp.MustCompile(`\b(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}`)},
	{reason: "1Password service account token", re: regexp.MustCompile(`\bops_[A-Za-z0-9+/=_-]{20,}`)},
	{reason: "Google API key", re: regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}`)},
	{reason: "OpenAI/xAI style secret key", re: regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{reason: "inline client_secret", re: regexp.MustCompile(`(?i)"?client_secret"?\s*[:=]\s*"?[A-Za-z0-9._-]{12,}`)},
	{reason: "inline refresh_token", re: regexp.MustCompile(`(?i)"?refresh_token"?\s*[:=]\s*"?[A-Za-z0-9._/-]{12,}`)},
}

// ScanDirForSecrets inspects every regular file under dir and returns findings
// for any file that appears to contain credentials or tokens.
func ScanDirForSecrets(dir string) ([]SecretFinding, error) {
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	var findings []SecretFinding
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			rel = path
		}
		if reason := suspiciousFilename(rel); reason != "" {
			findings = append(findings, SecretFinding{Path: rel, Reason: reason})
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, pat := range secretPatterns {
			if pat.re.Match(body) {
				findings = append(findings, SecretFinding{Path: rel, Reason: pat.reason})
				break
			}
		}
		return nil
	})
	return findings, err
}

func suspiciousFilename(rel string) string {
	lower := strings.ToLower(rel)
	switch {
	case strings.HasSuffix(lower, ".p8"), strings.HasSuffix(lower, ".pem"), strings.HasSuffix(lower, ".key"):
		return "private key filename"
	case strings.Contains(lower, "client_secret"), strings.Contains(lower, "service-account-token"):
		return "credential filename"
	default:
		return ""
	}
}
