package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

const DefaultFPS = 20

type AppConfig struct {
	MusicDir     string
	FPS          int
	StartupTrack string
}

type UserConfig struct {
	MusicDir string `json:"music_dir,omitempty" yaml:"music_dir,omitempty"`
	FPS      int    `json:"fps,omitempty" yaml:"fps,omitempty"`
}

// DefaultConfigPath is ~/.mf/config/bots/r3x/config.yaml.
func DefaultConfigPath() string {
	return paths.Resolve("").BotConfig(paths.BotR3X)
}

func LoadUserConfig(path string) UserConfig {
	if path == "" {
		path = DefaultConfigPath()
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return UserConfig{}
	}
	if strings.HasSuffix(strings.ToLower(path), ".json") {
		var cfg UserConfig
		if json.Unmarshal(body, &cfg) == nil {
			return cfg
		}
	}
	var ycfg coreconfig.R3XConfig
	if coreconfig.DecodeStrict(body, &ycfg) == nil {
		return UserConfig{MusicDir: ycfg.MusicDir, FPS: ycfg.FPS}
	}
	var jcfg UserConfig
	if json.Unmarshal(body, &jcfg) == nil {
		return jcfg
	}
	return UserConfig{}
}

func SaveUserConfig(path string, updates UserConfig) error {
	if path == "" {
		path = DefaultConfigPath()
	}
	cfg := LoadUserConfig(path)
	if updates.MusicDir != "" {
		cfg.MusicDir = updates.MusicDir
	}
	if updates.FPS != 0 {
		cfg.FPS = updates.FPS
	}
	if strings.HasSuffix(strings.ToLower(path), ".json") {
		body, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			return err
		}
		body = append(body, '\n')
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, body, 0o644)
	}
	ycfg := coreconfig.DefaultR3XConfig()
	if cfg.MusicDir != "" {
		ycfg.MusicDir = cfg.MusicDir
	}
	if cfg.FPS != 0 {
		ycfg.FPS = cfg.FPS
	}
	return coreconfig.SaveYAMLFile(path, ycfg)
}

func BootstrapText() []byte {
	return []byte("version: 1\nmusic_dir: \"\"\nfps: 20\ncloud_bucket: music\n")
}

func EnsureConfigFile(path string) error {
	if path == "" {
		path = DefaultConfigPath()
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, BootstrapText(), 0o644)
}

// AdoptLegacyConfig converts an old musica/rlc config.json to ~/.mf/config/bots/r3x/config.yaml once.
func AdoptLegacyConfig(path string) error {
	if path == "" {
		path = DefaultConfigPath()
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	home, _ := os.UserHomeDir()
	cfgBase := os.Getenv("XDG_CONFIG_HOME")
	if cfgBase == "" {
		cfgBase = filepath.Join(home, ".config")
	}
	candidates := []string{
		filepath.Join(cfgBase, "r2d2", "musica", "config.json"),
		filepath.Join(cfgBase, "musica", "config.json"),
		filepath.Join(cfgBase, "rlc", "config.json"),
	}
	for _, cand := range candidates {
		body, err := os.ReadFile(cand)
		if err != nil {
			continue
		}
		var legacy UserConfig
		if json.Unmarshal(body, &legacy) != nil {
			continue
		}
		return SaveUserConfig(path, legacy)
	}
	return nil
}

func BuildAppConfig(cliMusicDir string, cliFPS *int, configPath string) AppConfig {
	userCfg := LoadUserConfig(configPath)
	musicDir := ResolveMusicDir(cliMusicDir, userCfg.MusicDir)

	fps := userCfg.FPS
	if cliFPS != nil {
		fps = *cliFPS
	}
	if fps == 0 {
		fps = DefaultFPS
	} else if fps < 5 {
		fps = 5
	}

	return AppConfig{
		MusicDir: musicDir,
		FPS:      fps,
	}
}

func ResolveMusicDir(cliValue, fileValue string) string {
	if cliValue != "" {
		return AbsPath(cliValue)
	}
	if fileValue != "" {
		return AbsPath(fileValue)
	}
	return AbsPath("~/Music")
}

func AbsPath(path string) string {
	expanded := ExpandPath(path)
	abs, err := filepath.Abs(expanded)
	if err != nil {
		return expanded
	}
	return abs
}

func ExpandPath(path string) string {
	if path == "" {
		return path
	}
	if path == "~" || len(path) > 2 && path[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err == nil && home != "" {
			if path == "~" {
				return home
			}
			return filepath.Join(home, path[2:])
		}
	}
	return os.ExpandEnv(path)
}
