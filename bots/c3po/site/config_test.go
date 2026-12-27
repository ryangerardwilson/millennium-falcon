package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.env")
	body := "HOST=0.0.0.0\nPORT=9090\nDATABASE_URL=postgres://u:p@localhost/db\nPUBLIC_ORIGIN=https://ryangerardwilson.com/\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SITE_CONFIG", path)
	t.Setenv("HOST", "")
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("PUBLIC_ORIGIN", "")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.Host != "0.0.0.0" || cfg.Port != "9090" || cfg.Origin != "https://ryangerardwilson.com" || !cfg.Secure {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
}
