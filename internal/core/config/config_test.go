package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

func TestDecodeStrictRejectsUnknownFields(t *testing.T) {
	var cfg R3XConfig
	err := DecodeStrict([]byte("music_dir: ~/Music\nunknown_key: 1\n"), &cfg)
	if err == nil {
		t.Fatal("expected unknown field error, got nil")
	}
}

func TestValidateAllRefusesSecretsInConfigTree(t *testing.T) {
	home := t.TempDir()
	layout := paths.Resolve(home)
	if err := SaveYAMLFile(layout.BotConfig(paths.BotR2D2), R2D2Config{Version: 1}); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(layout.ConfigDir(), "bots", "r2d2", "leak.yaml")
	if err := os.WriteFile(bad, []byte("token: xoxp-1234567890-secretvalue\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := ValidateAll(layout)
	if err == nil || !strings.Contains(err.Error(), "secret detected") {
		t.Fatalf("ValidateAll = %v, want secret detected error", err)
	}
}

func TestMigrateConvertsLegacyConfigsAndIsolatesSecrets(t *testing.T) {
	home := t.TempDir()
	mustWrite(t, filepath.Join(home, ".tesseract", "config", "plugins.json"), `["ryan.clock"]`)
	mustWrite(t, filepath.Join(home, ".tesseract", "config", "slack.toml"), "refresh = \"15m\"\n")
	mustWrite(t, filepath.Join(home, ".config", "c3po", "ast", "config.toml"), "version = 1\nthreshold_loc = 4000\nmax_cc = 25\n")
	mustWrite(t, filepath.Join(home, ".config", "c3po", "pass", "service-account-token"), "ops_dummy_token_for_unit_test_only_1234567890")
	mustWrite(t, filepath.Join(home, ".config", "k2so", "config.toml"), "crypt = \"nebula\"\n[[task]]\nrepo = \"/tmp/r\"\n")
	mustWrite(t, filepath.Join(home, ".config", "r2d2", "musica", "config.json"), `{"music_dir":"/music","fps":30}`)

	layout := paths.Resolve(home)
	rep, err := Migrate(layout, false)
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if len(rep.Written) < 5 {
		t.Fatalf("expected >=5 written configs, got %v", rep.Written)
	}
	if len(rep.Secrets) != 1 {
		t.Fatalf("expected 1 secret migrated, got %v", rep.Secrets)
	}
	if err := ValidateAll(layout); err != nil {
		t.Fatalf("ValidateAll after Migrate: %v", err)
	}
	r3x, err := LoadR3X(layout)
	if err != nil || r3x.MusicDir != "/music" || r3x.FPS != 30 {
		t.Fatalf("LoadR3X = %+v, %v", r3x, err)
	}
	r2, err := LoadR2D2(layout)
	if err != nil || r2.AST.ThresholdLOC != 4000 || r2.AST.MaxCC != 25 {
		t.Fatalf("LoadR2D2 = %+v, %v", r2, err)
	}
	// Second run without --force is idempotent and skips existing files.
	rep2, err := Migrate(layout, false)
	if err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	if len(rep2.Written) != 0 {
		t.Fatalf("expected 0 writes on idempotent rerun, got %v", rep2.Written)
	}
}

type fakeS3 struct {
	objects map[string][]byte
}

func (f *fakeS3) Put(localPath, uri string) error {
	data, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}
	key := strings.TrimPrefix(uri, "s3://"+BackupBucket+"/")
	f.objects[key] = data
	return nil
}

func (f *fakeS3) Get(uri, localPath string) error {
	key := strings.TrimPrefix(uri, "s3://"+BackupBucket+"/")
	data, ok := f.objects[key]
	if !ok {
		return fmt.Errorf("missing %s", key)
	}
	return os.WriteFile(localPath, data, 0o644)
}

func (f *fakeS3) List(_ string) ([]string, error) {
	keys := make([]string, 0, len(f.objects))
	for k := range f.objects {
		keys = append(keys, k)
	}
	return keys, nil
}

func TestBackupAndRestoreRoundTrip(t *testing.T) {
	srcHome := t.TempDir()
	srcLayout := paths.Resolve(srcHome)
	if err := SaveYAMLFile(srcLayout.ShipConfig(), DefaultShipConfig()); err != nil {
		t.Fatal(err)
	}
	if err := SaveYAMLFile(srcLayout.BotConfig(paths.BotC3PO), DefaultC3POConfig()); err != nil {
		t.Fatal(err)
	}
	s3 := &fakeS3{objects: map[string][]byte{}}
	uploaded, err := Backup(srcLayout, s3)
	if err != nil || len(uploaded) != 2 {
		t.Fatalf("Backup = %v, %v", uploaded, err)
	}

	dstHome := t.TempDir()
	dstLayout := paths.Resolve(dstHome)
	restored, err := Restore(dstLayout, s3)
	if err != nil || len(restored) != 2 {
		t.Fatalf("Restore = %v, %v", restored, err)
	}
	got, err := LoadC3PO(dstLayout)
	if err != nil || got.Origin != "https://ryangerardwilson.com" {
		t.Fatalf("restored C3PO config = %+v, %v", got, err)
	}
}

func TestC3POReleaseNotesConfigDecodeAndDefaults(t *testing.T) {
	raw := `version: 1
origin: https://ryangerardwilson.com
release_notes:
  schedule: "*-*-* 05:00:00"
  publish_mode: publish
  worker:
    cmd: agy
  sources:
    - name: personal
      token_item: GH_PERSONAL_PAT
      owners: [ryangerardwilson, wiom-labs]
      exclude:
        - "american-dream-enterprises/*"
        - "*/MONO-REPO"
    - name: wiom
      token_item: GH_WIOM_PAT
      owners: [wiom-tech]
      visibility: abstract
`
	var cfg C3POConfig
	if err := DecodeStrict([]byte(raw), &cfg); err != nil {
		t.Fatalf("DecodeStrict: %v", err)
	}
	eff := cfg.ReleaseNotes.Effective()
	if !eff.IsEnabled() || !eff.OpenSpecEnabled() {
		t.Fatalf("expected enabled defaults, got %+v", eff)
	}
	if def := (C3POReleaseNotesConfig{}).Effective(); def.Schedule != "*-*-* *:00:00" {
		t.Fatalf("default schedule = %q, want hourly", def.Schedule)
	}
	if eff.LookbackHours != 24 || eff.Worker.Cmd != "agy" || eff.Worker.TimeoutSeconds != 300 {
		t.Fatalf("unexpected effective defaults: %+v", eff)
	}
	if len(eff.Sources) != 2 || eff.Sources[0].Branch != "main" || eff.Sources[0].Visibility != "auto" || eff.Sources[1].Visibility != "abstract" {
		t.Fatalf("unexpected sources: %+v", eff.Sources)
	}
}

func TestLocalS3AndConfigDesks(t *testing.T) {
	root := t.TempDir()
	s3Dir := t.TempDir()
	t.Setenv("MF_ROOT", root)
	t.Setenv("MF_LOCAL_S3_DIR", s3Dir)

	layout := paths.Resolve("")
	ship := DefaultShipConfig()
	ship.Desks = []DeskConfig{{
		ID:               "primary",
		Title:            "PRIMARY",
		SlackPreset:      "1",
		ClickUpTokenEnv:  "CLICKUP_TOKEN_PRIMARY",
		ClickUpWorkspace: "Main",
	}}
	if err := SaveYAMLFile(layout.ShipConfig(), ship); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := Run([]string{"desks"}, &out, &errOut); code != 0 {
		t.Fatalf("mf config desks: code=%d err=%s", code, errOut.String())
	}
	var projected struct {
		Desks []DeskConfig `json:"desks"`
	}
	if err := json.Unmarshal(out.Bytes(), &projected); err != nil {
		t.Fatalf("decode desks json: %v (%q)", err, out.String())
	}
	if len(projected.Desks) != 1 || projected.Desks[0].ID != "primary" || projected.Desks[0].SlackPreset != "1" {
		t.Fatalf("unexpected projected desks: %+v", projected.Desks)
	}

	out.Reset()
	errOut.Reset()
	if code := Run([]string{"backup"}, &out, &errOut); code != 0 {
		t.Fatalf("mf config backup via LocalS3: code=%d err=%s", code, errOut.String())
	}
	// Wipe config and restore from MF_LOCAL_S3_DIR.
	if err := os.RemoveAll(layout.ConfigDir()); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"restore"}, &out, &errOut); code != 0 {
		t.Fatalf("mf config restore via LocalS3: code=%d err=%s", code, errOut.String())
	}
	restored, err := LoadShip(layout)
	if err != nil || len(restored.Desks) != 1 || restored.Desks[0].ID != "primary" {
		t.Fatalf("restored ship = %+v, %v", restored, err)
	}
}

func mustWrite(t *testing.T, path, content string) {

	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
