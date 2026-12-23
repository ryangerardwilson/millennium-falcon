package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
	"gopkg.in/yaml.v3"
)

// DecodeStrict decodes YAML into dst, rejecting unknown fields so typos fail
// loudly at the boundary. An empty document leaves dst at its default value.
func DecodeStrict(raw []byte, dst any) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(dst); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// LoadYAMLFile reads path and decodes it strictly into dst. When path does not
// exist, dst is left untouched and nil is returned.
func LoadYAMLFile(path string, dst any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := DecodeStrict(raw, dst); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

// SaveYAMLFile atomically writes src as YAML to path with mode 0644.
func SaveYAMLFile(path string, src any) error {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(src); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("rename %s: %w", path, err)
	}
	return nil
}

// LoadShip loads ~/.mf/config/ship.yaml with defaults applied.
func LoadShip(layout paths.Layout) (ShipConfig, error) {
	cfg := DefaultShipConfig()
	if err := LoadYAMLFile(layout.ShipConfig(), &cfg); err != nil {
		return ShipConfig{}, err
	}
	return cfg, nil
}

// LoadR2D2 loads ~/.mf/config/bots/r2d2/config.yaml.
func LoadR2D2(layout paths.Layout) (R2D2Config, error) {
	cfg := R2D2Config{Version: 1}
	if err := LoadYAMLFile(layout.BotConfig(paths.BotR2D2), &cfg); err != nil {
		return R2D2Config{}, err
	}
	return cfg, nil
}

// LoadK2SO loads ~/.mf/config/bots/k2so/config.yaml.
func LoadK2SO(layout paths.Layout) (K2SOConfig, error) {
	cfg := K2SOConfig{Version: 1, Crypt: "nebula", Nebula: "nebula"}
	if err := LoadYAMLFile(layout.BotConfig(paths.BotK2SO), &cfg); err != nil {
		return K2SOConfig{}, err
	}
	return cfg, nil
}

// LoadC3PO loads ~/.mf/config/bots/c3po/config.yaml with defaults applied.
func LoadC3PO(layout paths.Layout) (C3POConfig, error) {
	cfg := DefaultC3POConfig()
	if err := LoadYAMLFile(layout.BotConfig(paths.BotC3PO), &cfg); err != nil {
		return C3POConfig{}, err
	}
	return cfg, nil
}

// LoadR3X loads ~/.mf/config/bots/r3x/config.yaml with defaults applied.
func LoadR3X(layout paths.Layout) (R3XConfig, error) {
	cfg := DefaultR3XConfig()
	if err := LoadYAMLFile(layout.BotConfig(paths.BotR3X), &cfg); err != nil {
		return R3XConfig{}, err
	}
	return cfg, nil
}

// LoadL337 loads ~/.mf/config/bots/l337/config.yaml with defaults applied.
func LoadL337(layout paths.Layout) (L337Config, error) {
	cfg := DefaultL337Config()
	if err := LoadYAMLFile(layout.BotConfig(paths.BotL337), &cfg); err != nil {
		return L337Config{}, err
	}
	return cfg, nil
}

// ValidateAll validates ship.yaml, every bot config.yaml, and ensures no
// secrets exist under ~/.mf/config/.
func ValidateAll(layout paths.Layout) error {
	if _, err := LoadShip(layout); err != nil {
		return err
	}
	if _, err := LoadR2D2(layout); err != nil {
		return err
	}
	if _, err := LoadK2SO(layout); err != nil {
		return err
	}
	if _, err := LoadC3PO(layout); err != nil {
		return err
	}
	if _, err := LoadR3X(layout); err != nil {
		return err
	}
	if _, err := LoadL337(layout); err != nil {
		return err
	}
	findings, err := ScanDirForSecrets(layout.ConfigDir())
	if err != nil {
		return err
	}
	if len(findings) > 0 {
		return fmt.Errorf("secret detected in config tree: %s (%s)", findings[0].Path, findings[0].Reason)
	}
	return nil
}
