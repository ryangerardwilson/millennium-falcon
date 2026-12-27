package bootstrap

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

type fakeS3 struct {
	archive []byte
	gets    int
}

func (f *fakeS3) Put(localPath, _ string) error {
	raw, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}
	f.archive = raw
	return nil
}

func (f *fakeS3) Get(_, localPath string) error {
	f.gets++
	if len(f.archive) == 0 {
		return errors.New("not found")
	}
	return os.WriteFile(localPath, f.archive, 0o600)
}

func (f *fakeS3) List(_ string) ([]string, error) { return nil, nil }

type fakeCrypt struct {
	items map[string]string
	gets  int
}

func (f *fakeCrypt) Get(vault, title string) (string, error) {
	f.gets++
	v, ok := f.items[vault+"/"+title]
	if !ok {
		return "", errors.New("not found: " + title)
	}
	return v, nil
}

func (f *fakeCrypt) Put(vault, title, value string) error {
	if f.items == nil {
		f.items = map[string]string{}
	}
	f.items[vault+"/"+title] = value
	return nil
}

type fakeGH struct {
	authed bool
	token  string
	logins int
}

func (g *fakeGH) Authenticated() bool { return g.authed }
func (g *fakeGH) Login(token string) error {
	g.logins++
	g.token = token
	g.authed = true
	return nil
}

func TestFreshLaptopBootstrapLoadsAllCredentialsFromCryptWithZeroPostBootstrap(t *testing.T) {
	// 1. Seed a valid backup archive in fakeS3 and a valid secrets bundle in fakeCrypt.
	srcHome := t.TempDir()
	srcLayout := paths.Layout{Home: srcHome, Root: filepath.Join(srcHome, ".mf"), Runtime: t.TempDir()}
	if err := coreconfig.SaveYAMLFile(srcLayout.ShipConfig(), coreconfig.DefaultShipConfig()); err != nil {
		t.Fatal(err)
	}
	s3 := &fakeS3{}
	if _, err := coreconfig.Backup(srcLayout, s3); err != nil {
		t.Fatal(err)
	}

	srcSecrets := srcLayout.BotSecretsDir(paths.BotR2D2)
	for rel, body := range map[string]string{
		"gmail/credentials/a.json": `{"client":"a"}`,
		"gmail/tokens/a.json":      `{"token":"ta"}`,
		"gcal/credentials/b.json":  `{"client":"b"}`,
		"gcal/tokens/b.json":       `{"token":"tb"}`,
		"slack/config.json":        `{"slack":"s"}`,
	} {
		if err := writeSecretFile(filepath.Join(srcSecrets, filepath.FromSlash(rel)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	crypt := &fakeCrypt{items: map[string]string{
		"Root/" + itemSSHKey:        "-----BEGIN OPENSSH PRIVATE KEY-----\nFAKEKEY\n-----END OPENSSH PRIVATE KEY-----",
		"Root/" + itemSSHPub:        "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAFAKE test@host",
		"Root/" + itemSSHProxyToken: "proxy-tok'123",
		"Root/" + itemGHPAT:         "ghp_fake_pat",
	}}
	n, err := PushSecretsBundle(srcLayout, crypt)
	if err != nil || n != 5 {
		t.Fatalf("PushSecretsBundle: n=%d err=%v", n, err)
	}

	// 2. Simulate a brand-new laptop with ONLY OP_SERVICE_ACCOUNT_TOKEN + nebula + git + gh.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("MF_ROOT", filepath.Join(home, ".mf"))
	t.Setenv("C3PO_ACTOR", "")
	t.Setenv("OP_SERVICE_ACCOUNT_TOKEN", "ops_fake_seed_token")
	for _, dir := range []string{".claude", ".codex", ".grok"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	gh := &fakeGH{}
	synced := false
	l337Synced := false
	rep := Execute(Options{
		Layout:     paths.Resolve(home),
		S3:         s3,
		Crypt:      crypt,
		GH:         gh,
		LookPath:   func(name string) (string, error) { return "/usr/bin/" + name, nil },
		SyncSkills: func() error { synced = true; return nil },
		SyncL337:   func() error { l337Synced = true; return nil },
	})
	if len(rep.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", rep.Warnings)
	}
	if s3.gets != 1 || !synced || !l337Synced || gh.logins != 1 || gh.token != "ghp_fake_pat" {
		t.Fatalf("gets=%d synced=%v l337=%v gh=%+v", s3.gets, synced, l337Synced, gh)
	}

	// Verify every single credential, SSH file, secret mirror, config, and harness file exists.
	mfBin := filepath.Join(home, ".local", "bin", "mf")
	for _, check := range []struct {
		path string
		want string
	}{
		{filepath.Join(home, ".mf", "secrets", "r2d2", "pass", "service-account-token"), "ops_fake_seed_token"},
		{filepath.Join(home, ".config", "c3po", "pass", "service-account-token"), "ops_fake_seed_token"},
		{filepath.Join(home, ".ssh", "keys", "vultr-del-vc2"), "OPENSSH PRIVATE KEY"},
		{filepath.Join(home, ".ssh", "keys", "vultr-del-vc2.pub"), "ssh-ed25519"},
		{filepath.Join(home, ".ssh", "del-vc2-proxy"), "wss://ssh.ryangerardwilson.com"},
		{filepath.Join(home, ".ssh", "config"), "Host del-vc2"},
		{filepath.Join(home, ".mf", "secrets", "r2d2", "gmail", "tokens", "a.json"), `"token":"ta"`},
		{filepath.Join(home, ".local", "share", "c3po", "gmail", "tokens", "a.json"), `"token":"ta"`},
		{filepath.Join(home, ".config", "c3po", "slack", "config.json"), `"slack":"s"`},
		{paths.Resolve(home).ShipConfig(), "version:"},
		{filepath.Join(home, ".agents", "AGENTS.md"), "mf r2d2 ast boundary"},
		{filepath.Join(home, ".gemini", "config", "mcp_config.json"), mfBin},
		{filepath.Join(home, ".gemini", "config", "hooks.json"), mfBin + " r2d2 ast hook"},
		{filepath.Join(home, ".claude.json"), mfBin},
		{filepath.Join(home, ".claude", "settings.json"), mfBin + " r2d2 ast hook"},
		{filepath.Join(home, ".codex", "config.toml"), "[mcp_servers.l337]"},
		{filepath.Join(home, ".codex", "hooks.json"), mfBin + " r2d2 ast hook"},
		{filepath.Join(home, ".grok", "config.toml"), "[[hooks.PreToolUse]]"},
	} {
		raw, err := os.ReadFile(check.path)
		if err != nil || !strings.Contains(string(raw), check.want) {
			t.Fatalf("%s missing %q: %v\n%s", check.path, check.want, err, raw)
		}
	}

	// 3. Second run must be completely idempotent: zero additional crypt/S3/gh calls!
	prevCryptGets := crypt.gets
	rep2 := Execute(Options{
		Layout:     paths.Resolve(home),
		S3:         s3,
		Crypt:      crypt,
		GH:         gh,
		LookPath:   func(name string) (string, error) { return "/usr/bin/" + name, nil },
		SyncSkills: func() error { return nil },
		SyncL337:   func() error { return nil },
	})
	if s3.gets != 1 || crypt.gets != prevCryptGets || gh.logins != 1 || len(rep2.Warnings) != 0 {
		t.Fatalf("second run not idempotent: s3=%d crypt=%d->%d gh=%d warns=%v", s3.gets, prevCryptGets, crypt.gets, gh.logins, rep2.Warnings)
	}
}

func TestBootstrapWithoutNebulaWarnsGracefully(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("MF_ROOT", filepath.Join(home, ".mf"))
	t.Setenv("C3PO_ACTOR", "")
	t.Setenv("OP_SERVICE_ACCOUNT_TOKEN", "")
	rep := Execute(Options{
		Layout:   paths.Resolve(home),
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
	})
	if len(rep.Warnings) == 0 {
		t.Fatalf("expected warning when nebula is missing")
	}
}

func TestEnsureMiseTrustedConfigPathsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".config", "mise", "config.toml")
	initial := "[tools]\nnode = \"26.13.1\"\n\n[settings.upgrade]\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	roots := []string{"/home/u/.local/state/c3po/harness/sessions", "/home/u/.local/state/k2so/harness/sessions"}
	changed, err := ensureMiseTrustedConfigPaths(path, roots)
	if err != nil || !changed {
		t.Fatalf("first call: changed=%v err=%v", changed, err)
	}
	raw, _ := os.ReadFile(path)
	got := string(raw)
	for _, want := range []string{"[tools]", "[settings.upgrade]", "[settings]", roots[0], roots[1]} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	changed2, err := ensureMiseTrustedConfigPaths(path, roots)
	if err != nil || changed2 {
		t.Fatalf("second call should be no-op: changed=%v err=%v", changed2, err)
	}
}
