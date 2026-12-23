package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigAllowsALeftoverProofKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.env")
	body := "DATABASE_URL=postgres://rgw@127.0.0.1/rgw\nSESSION_SECRET=secret\nPUBLIC_ORIGIN=https://ryangerardwilson.com\nXAI_API_KEY=test-key\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SITE_CONFIG", path)
	for _, name := range []string{"DATABASE_URL", "SESSION_SECRET", "PUBLIC_ORIGIN", "XAI_API_KEY", "HOST", "PORT", "MEDIA_DIR", "GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET"} {
		t.Setenv(name, "")
	}
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseURL != "postgres://rgw@127.0.0.1/rgw" || cfg.SessionSecret != "secret" || cfg.Origin != "https://ryangerardwilson.com" {
		t.Fatalf("database %q origin %q", cfg.DatabaseURL, cfg.Origin)
	}
}
