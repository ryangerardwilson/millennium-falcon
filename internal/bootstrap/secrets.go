package bootstrap

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

const (
	cryptVault           = "Root"
	itemSSHKey           = "VULTR_DEL_VC2_KEY"
	itemSSHPub           = "VULTR_DEL_VC2_PUB"
	itemSSHProxyToken    = "NEBULA_SSH_PROXY_TOKEN"
	itemGHPAT            = "GH_PERSONAL_PAT"
	itemMFSecretsBundle  = "MF_SECRETS_BUNDLE"
	delVC2HostName       = "139.84.176.194"
	delVC2User           = "root"
	delVC2WstunnelOrigin = "wss://ssh.ryangerardwilson.com"
)

// CryptClient reads and writes 1Password items via nebula crypt.
type CryptClient interface {
	Get(vault, title string) (string, error)
	Put(vault, title, value string) error
}

// NebulaCrypt shells out to the installed nebula CLI.
type NebulaCrypt struct {
	Bin string
}

func (n NebulaCrypt) bin() string {
	if strings.TrimSpace(n.Bin) != "" {
		return n.Bin
	}
	return "nebula"
}

func (n NebulaCrypt) Get(vault, title string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(n.bin(), "crypt", vault, title)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("nebula crypt %s %s: %s", vault, title, msg)
	}
	return strings.TrimRight(stdout.String(), "\r\n"), nil
}

func (n NebulaCrypt) Put(vault, title, value string) error {
	editCmd := exec.Command(n.bin(), "crypt", vault, "--edit", title)
	editCmd.Stdin = strings.NewReader(value)
	if out, err := editCmd.CombinedOutput(); err == nil {
		return nil
	} else if !strings.Contains(strings.ToLower(string(out)), "no ") {
		// Fall through to create if item does not exist yet; otherwise try create anyway
		// because nebula crypt prints "No matches..." or "No item named..." when absent.
		_ = out
	}
	createCmd := exec.Command(n.bin(), "crypt", vault, "--create", "--title", title, "--category", "api-credential")
	createCmd.Stdin = strings.NewReader(value)
	if out, err := createCmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("nebula crypt %s --create %s: %s", vault, title, msg)
	}
	return nil
}

// GHClient checks and establishes GitHub CLI authentication.
type GHClient interface {
	Authenticated() bool
	Login(token string) error
}

// SystemGH shells out to the installed gh CLI.
type SystemGH struct{}

func (SystemGH) Authenticated() bool {
	cmd := exec.Command("gh", "auth", "status")
	cmd.Env = cleanGHEnv()
	return cmd.Run() == nil
}

func (SystemGH) Login(token string) error {
	login := exec.Command("gh", "auth", "login", "--with-token")
	login.Stdin = strings.NewReader(strings.TrimSpace(token) + "\n")
	login.Env = cleanGHEnv()
	if out, err := login.CombinedOutput(); err != nil {
		return fmt.Errorf("gh auth login failed: %s", strings.TrimSpace(string(out)))
	}
	setup := exec.Command("gh", "auth", "setup-git")
	setup.Env = cleanGHEnv()
	if out, err := setup.CombinedOutput(); err != nil {
		return fmt.Errorf("gh auth setup-git failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func cleanGHEnv() []string {
	var out []string
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "GH_TOKEN=") || strings.HasPrefix(entry, "GITHUB_TOKEN=") {
			continue
		}
		out = append(out, entry)
	}
	return append(out, "GIT_TERMINAL_PROMPT=0")
}

// ensureOPToken mirrors the 1Password service account token between
// OP_SERVICE_ACCOUNT_TOKEN, ~/.mf/secrets/r2d2/pass/service-account-token, and
// ~/.config/c3po/pass/service-account-token (all mode 0600) so nebula crypt
// works permanently with no env var.
func ensureOPToken(layout paths.Layout, rep *Report) bool {
	mfPath := filepath.Join(layout.BotSecretsDir(paths.BotR2D2), "pass", "service-account-token")
	legacyPath := filepath.Join(layout.Home, ".config", "c3po", "pass", "service-account-token")

	token := strings.TrimSpace(os.Getenv("OP_SERVICE_ACCOUNT_TOKEN"))
	if token == "" {
		token = readTrimmed(mfPath)
	}
	if token == "" {
		token = readTrimmed(legacyPath)
	}
	if token == "" {
		return false
	}
	wrote := false
	for _, dst := range []string{mfPath, legacyPath} {
		if readTrimmed(dst) != "" {
			continue
		}
		if err := writeSecretFile(dst, []byte(token+"\n"), 0o600); err != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("1Password token write %s: %v", dst, err))
			continue
		}
		wrote = true
	}
	if wrote {
		rep.Actions = append(rep.Actions, "crypt: persisted 1Password service account token")
	}
	return true
}

func bootstrapCredentials(opts Options, nebulaOK bool, rep *Report) {
	hasToken := ensureOPToken(opts.Layout, rep)
	if !nebulaOK {
		return
	}
	if !hasToken {
		rep.Warnings = append(rep.Warnings, "1Password service account token not found (set OP_SERVICE_ACCOUNT_TOKEN or ~/.config/c3po/pass/service-account-token to load credentials from nebula crypt)")
		return
	}
	bootstrapSSH(opts.Layout.Home, opts.Crypt, opts.LookPath, rep)
	bootstrapGH(opts.GH, opts.Crypt, opts.LookPath, rep)
	bootstrapSecretsBundle(opts.Layout, opts.Crypt, rep)
}

func bootstrapSSH(home string, crypt CryptClient, look func(string) (string, error), rep *Report) {
	keyPath := filepath.Join(home, ".ssh", "keys", "vultr-del-vc2")
	pubPath := filepath.Join(home, ".ssh", "keys", "vultr-del-vc2.pub")
	proxyPath := filepath.Join(home, ".ssh", "del-vc2-proxy")
	cfgPath := filepath.Join(home, ".ssh", "config")

	if !fileExists(keyPath) {
		val, err := crypt.Get(cryptVault, itemSSHKey)
		if err != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("ssh key: %v", err))
		} else if err := writeSecretFile(keyPath, []byte(strings.TrimSpace(val)+"\n"), 0o600); err != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("ssh key write: %v", err))
		} else {
			rep.Actions = append(rep.Actions, "crypt: wrote "+keyPath)
		}
	}
	if !fileExists(pubPath) {
		val, err := crypt.Get(cryptVault, itemSSHPub)
		if err != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("ssh pubkey: %v", err))
		} else if err := writeSecretFile(pubPath, []byte(strings.TrimSpace(val)+"\n"), 0o644); err != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("ssh pubkey write: %v", err))
		} else {
			rep.Actions = append(rep.Actions, "crypt: wrote "+pubPath)
		}
	}
	if !fileExists(proxyPath) {
		token, err := crypt.Get(cryptVault, itemSSHProxyToken)
		if err != nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("ssh proxy token: %v", err))
		} else {
			wstunnel, lerr := look("wstunnel")
			if lerr != nil || strings.TrimSpace(wstunnel) == "" {
				wstunnel = filepath.Join(home, ".local", "bin", "wstunnel")
			}
			script := proxyScript(strings.TrimSpace(token), wstunnel)
			if err := writeSecretFile(proxyPath, []byte(script), 0o700); err != nil {
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("ssh proxy write: %v", err))
			} else {
				rep.Actions = append(rep.Actions, "crypt: wrote "+proxyPath)
			}
		}
	}
	if changed, err := ensureSSHConfig(cfgPath, proxyPath); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("ssh config: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "crypt: ensured Host del-vc2 in "+cfgPath)
	}
}

func proxyScript(token, wstunnel string) string {
	return "#!/bin/sh\nexec env -u NO_COLOR " +
		shQuote(wstunnel) +
		" client --log-lvl=off --tls-verify-certificate --connection-retry-max-backoff 15s -L stdio://127.0.0.1:22 -P " +
		shQuote(token) + " " + delVC2WstunnelOrigin + "\n"
}

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func ensureSSHConfig(cfgPath, proxyPath string) (bool, error) {
	raw, err := os.ReadFile(cfgPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	text := string(raw)
	if strings.Contains(text, "Host del-vc2") {
		return false, nil
	}
	block := fmt.Sprintf("Host del-vc2\n    HostName %s\n    User %s\n    IdentityFile ~/.ssh/keys/vultr-del-vc2\n    IdentitiesOnly yes\n    ProxyCommand %s\n",
		delVC2HostName, delVC2User, proxyPath)
	next := block
	if strings.TrimSpace(text) != "" {
		next = strings.TrimRight(text, "\n") + "\n\n" + block
	}
	return true, writeSecretFile(cfgPath, []byte(next), 0o600)
}

func bootstrapGH(gh GHClient, crypt CryptClient, look func(string) (string, error), rep *Report) {
	if !hasCommand(look, "gh") {
		return
	}
	if gh.Authenticated() {
		return
	}
	token, err := crypt.Get(cryptVault, itemGHPAT)
	if err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("gh auth: %v", err))
		return
	}
	if err := gh.Login(token); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("gh auth: %v", err))
		return
	}
	rep.Actions = append(rep.Actions, "crypt: authenticated gh CLI and git helper")
}

func bootstrapSecretsBundle(layout paths.Layout, crypt CryptClient, rep *Report) {
	r2d2Secrets := layout.BotSecretsDir(paths.BotR2D2)
	if !needsSecretsBundle(r2d2Secrets, layout.Home) {
		return
	}
	encoded, err := crypt.Get(cryptVault, itemMFSecretsBundle)
	if err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("secrets bundle: %v", err))
		return
	}
	count, err := restoreSecretsBundle(layout, encoded)
	if err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("secrets bundle extract: %v", err))
		return
	}
	if count > 0 {
		rep.Actions = append(rep.Actions, fmt.Sprintf("crypt: restored %d bot secret files from nebula crypt", count))
	}
}

func needsSecretsBundle(r2d2Secrets, home string) bool {
	checks := []string{
		filepath.Join(r2d2Secrets, "gmail", "tokens"),
		filepath.Join(r2d2Secrets, "gcal", "tokens"),
		filepath.Join(r2d2Secrets, "slack", "config.json"),
		filepath.Join(home, ".local", "share", "c3po", "gmail", "tokens"),
		filepath.Join(home, ".local", "share", "c3po", "gcal", "tokens"),
		filepath.Join(home, ".config", "c3po", "slack", "config.json"),
	}
	for _, p := range checks {
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			return true
		}
	}
	return false
}

// PushSecretsBundle packs ~/.mf/secrets/r2d2/{gcal,gmail,slack} into a
// base64-encoded tar.gz and saves it to MF_SECRETS_BUNDLE in nebula crypt Root.
func PushSecretsBundle(layout paths.Layout, crypt CryptClient) (int, error) {
	if crypt == nil {
		crypt = NebulaCrypt{}
	}
	r2d2Secrets := layout.BotSecretsDir(paths.BotR2D2)
	encoded, count, err := encodeSecretsBundle(r2d2Secrets)
	if err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, fmt.Errorf("no secret files found under %s/{gcal,gmail,slack}", r2d2Secrets)
	}
	if err := crypt.Put(cryptVault, itemMFSecretsBundle, encoded); err != nil {
		return 0, err
	}
	return count, nil
}

func encodeSecretsBundle(r2d2Secrets string) (string, int, error) {
	var rels []string
	for _, sub := range []string{"gcal", "gmail", "slack"} {
		base := filepath.Join(r2d2Secrets, sub)
		if _, err := os.Stat(base); errors.Is(err, os.ErrNotExist) {
			continue
		}
		err := filepath.WalkDir(base, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() {
				return walkErr
			}
			rel, err := filepath.Rel(r2d2Secrets, path)
			if err != nil {
				return err
			}
			rels = append(rels, filepath.ToSlash(rel))
			return nil
		})
		if err != nil {
			return "", 0, err
		}
	}
	sort.Strings(rels)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, rel := range rels {
		data, err := os.ReadFile(filepath.Join(r2d2Secrets, filepath.FromSlash(rel)))
		if err != nil {
			return "", 0, err
		}
		if err := tw.WriteHeader(&tar.Header{Name: rel, Mode: 0o600, Size: int64(len(data))}); err != nil {
			return "", 0, err
		}
		if _, err := tw.Write(data); err != nil {
			return "", 0, err
		}
	}
	if err := tw.Close(); err != nil {
		return "", 0, err
	}
	if err := gz.Close(); err != nil {
		return "", 0, err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), len(rels), nil
}

func restoreSecretsBundle(layout paths.Layout, encoded string) (int, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return 0, fmt.Errorf("decode bundle: %w", err)
	}
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return 0, fmt.Errorf("gunzip bundle: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	r2d2Secrets := layout.BotSecretsDir(paths.BotR2D2)
	wrote := 0
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return wrote, err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		clean := filepath.Clean(hdr.Name)
		if filepath.IsAbs(clean) || clean == "." || strings.HasPrefix(clean, "..") {
			return wrote, fmt.Errorf("unsafe archive entry %q", hdr.Name)
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return wrote, err
		}
		mfDst := filepath.Join(r2d2Secrets, clean)
		if !fileExists(mfDst) {
			if err := writeSecretFile(mfDst, data, 0o600); err != nil {
				return wrote, err
			}
			wrote++
		}
		if mirror := legacySecretPath(layout.Home, filepath.ToSlash(clean)); mirror != "" && !fileExists(mirror) {
			if err := writeSecretFile(mirror, data, 0o600); err != nil {
				return wrote, err
			}
		}
	}
	return wrote, nil
}

// legacySecretPath maps an r2d2 secret relative path onto the runtime XDG path
// still consulted by r2d2 gmail, gcal, and slack.
func legacySecretPath(home, rel string) string {
	switch {
	case strings.HasPrefix(rel, "gmail/credentials/"):
		return filepath.Join(home, ".config", "c3po", filepath.FromSlash(rel))
	case strings.HasPrefix(rel, "gmail/tokens/"):
		return filepath.Join(home, ".local", "share", "c3po", filepath.FromSlash(rel))
	case strings.HasPrefix(rel, "gcal/credentials/"):
		return filepath.Join(home, ".config", "c3po", filepath.FromSlash(rel))
	case strings.HasPrefix(rel, "gcal/tokens/"):
		return filepath.Join(home, ".local", "share", "c3po", filepath.FromSlash(rel))
	case rel == "slack/config.json":
		return filepath.Join(home, ".config", "c3po", "slack", "config.json")
	default:
		return ""
	}
}

func mirrorGmailSignatures(layout paths.Layout) {
	srcDir := filepath.Join(layout.BotConfigDir(paths.BotR2D2), "gmail", "signatures")
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return
	}
	dstDir := filepath.Join(layout.Home, ".config", "c3po", "gmail", "signatures")
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		dst := filepath.Join(dstDir, entry.Name())
		if fileExists(dst) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(srcDir, entry.Name()))
		if err != nil {
			continue
		}
		_ = os.MkdirAll(dstDir, 0o755)
		_ = os.WriteFile(dst, data, 0o644)
	}
}

func readTrimmed(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func writeSecretFile(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, mode)
}
