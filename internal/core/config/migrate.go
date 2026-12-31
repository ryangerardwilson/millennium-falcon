package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

// MigrateReport summarizes what Migrate wrote into ~/.mf.
type MigrateReport struct {
	Written []string
	Secrets []string
	Skipped []string
}

// Migrate converts legacy configs under ~/.tesseract/config, ~/.config/c3po,
// ~/.config/k2so, and ~/.config/r2d2/musica into ~/.mf/config/ and copies
// local credentials/tokens into mode-0700 ~/.mf/secrets/. Existing destination
// files are preserved unless force is true.
func Migrate(layout paths.Layout, force bool) (MigrateReport, error) {
	var rep MigrateReport
	if err := migrateShip(layout, force, &rep); err != nil {
		return rep, err
	}
	if err := migrateR2D2(layout, force, &rep); err != nil {
		return rep, err
	}
	if err := migrateK2SO(layout, force, &rep); err != nil {
		return rep, err
	}
	if err := migrateC3PO(layout, force, &rep); err != nil {
		return rep, err
	}
	if err := migrateR3X(layout, force, &rep); err != nil {
		return rep, err
	}
	if err := migrateL337(layout, force, &rep); err != nil {
		return rep, err
	}
	if err := migrateSecrets(layout, force, &rep); err != nil {
		return rep, err
	}
	return rep, nil
}

func writeYAMLIfNeeded(path string, src any, force bool, rep *MigrateReport) error {
	if !force {
		if _, err := os.Stat(path); err == nil {
			rep.Skipped = append(rep.Skipped, path)
			return nil
		}
	}
	if err := SaveYAMLFile(path, src); err != nil {
		return err
	}
	rep.Written = append(rep.Written, path)
	return nil
}

func migrateShip(layout paths.Layout, force bool, rep *MigrateReport) error {
	cfg := DefaultShipConfig()
	legacyDir := filepath.Join(layout.Home, ".tesseract", "config")
	if raw, err := os.ReadFile(filepath.Join(legacyDir, "plugins.json")); err == nil {
		var plugins []string
		if json.Unmarshal(raw, &plugins) == nil {
			cfg.Plugins = plugins
		}
	}
	if raw, err := os.ReadFile(filepath.Join(legacyDir, "desks.json")); err == nil {
		var wrapped struct {
			Desks []DeskConfig `json:"desks"`
		}
		if json.Unmarshal(raw, &wrapped) == nil && len(wrapped.Desks) > 0 {
			cfg.Desks = wrapped.Desks
		} else {
			var desks []DeskConfig
			if json.Unmarshal(raw, &desks) == nil {
				cfg.Desks = desks
			}
		}
	}
	if raw, err := os.ReadFile(filepath.Join(legacyDir, "slack.toml")); err == nil {
		var legacy struct {
			Model   string `toml:"model"`
			Refresh string `toml:"refresh"`
			Browser string `toml:"browser"`
			Grok    string `toml:"grok"`
		}
		if _, err := toml.Decode(string(raw), &legacy); err == nil {
			if legacy.Model != "" {
				cfg.Slack.Model = legacy.Model
			}
			if legacy.Refresh != "" {
				cfg.Slack.Refresh = legacy.Refresh
			}
			if legacy.Browser != "" {
				cfg.Slack.Browser = legacy.Browser
			}
			if legacy.Grok != "" {
				cfg.Slack.Grok = legacy.Grok
			}
		}
	}
	return writeYAMLIfNeeded(layout.ShipConfig(), cfg, force, rep)
}

func migrateR2D2(layout paths.Layout, force bool, rep *MigrateReport) error {
	cfg := R2D2Config{Version: 1, Pass: PassConfig{DefaultVault: "Root"}}
	legacyBase := filepath.Join(layout.Home, ".config", "c3po")
	loadLegacyAST(filepath.Join(legacyBase, "ast", "config.toml"), &cfg.AST)
	loadLegacyO(filepath.Join(legacyBase, "o", "config.json"), &cfg.O)
	loadLegacyGmail(filepath.Join(legacyBase, "gmail", "config.json"), &cfg.Gmail)
	loadLegacyGCal(filepath.Join(legacyBase, "gcal", "config.json"), &cfg.GCal)
	if err := copyOptionalDir(
		filepath.Join(legacyBase, "gmail", "signatures"),
		filepath.Join(layout.BotConfigDir(paths.BotR2D2), "gmail", "signatures"),
		0o644,
		force,
		&rep.Written,
	); err != nil {
		return err
	}
	if err := copyOptionalDir(
		filepath.Join(legacyBase, "looptab"),
		filepath.Join(layout.CockpitConfigDir(), "looptab"),
		0o644,
		force,
		&rep.Written,
	); err != nil {
		return err
	}
	return writeYAMLIfNeeded(layout.BotConfig(paths.BotR2D2), cfg, force, rep)
}

func loadLegacyAST(path string, dst *ASTConfig) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var legacy struct {
		Version       int      `toml:"version"`
		ThresholdLOC  int      `toml:"threshold_loc"`
		Include       []string `toml:"include"`
		Exclude       []string `toml:"exclude"`
		Prose         []string `toml:"prose"`
		MaxMapEntries int      `toml:"max_map_entries"`
		MaxCC         int      `toml:"max_cc"`
		Enforcement   struct {
			Mode                   string `toml:"mode"`
			DenyWholeFileRead      bool   `toml:"deny_whole_file_read"`
			RequireHashBeforePatch bool   `toml:"require_hash_before_patch"`
			MaxReadLines           int    `toml:"max_read_lines"`
			MaxSearchHits          int    `toml:"max_search_hits"`
			CountProse             bool   `toml:"count_prose"`
		} `toml:"enforcement"`
		Cache struct {
			Dir string `toml:"dir"`
		} `toml:"cache"`
		Generators struct {
			Allow []string `toml:"allow"`
		} `toml:"generators"`
	}
	if _, err := toml.Decode(string(raw), &legacy); err != nil {
		return
	}
	*dst = ASTConfig{
		Version:       legacy.Version,
		ThresholdLOC:  legacy.ThresholdLOC,
		Include:       legacy.Include,
		Exclude:       legacy.Exclude,
		Prose:         legacy.Prose,
		MaxMapEntries: legacy.MaxMapEntries,
		MaxCC:         legacy.MaxCC,
		CacheDir:      legacy.Cache.Dir,
		Generators:    legacy.Generators.Allow,
		Enforcement: ASTEnforcement{
			Mode:                   legacy.Enforcement.Mode,
			DenyWholeFileRead:      legacy.Enforcement.DenyWholeFileRead,
			RequireHashBeforePatch: legacy.Enforcement.RequireHashBeforePatch,
			MaxReadLines:           legacy.Enforcement.MaxReadLines,
			MaxSearchHits:          legacy.Enforcement.MaxSearchHits,
			CountProse:             legacy.Enforcement.CountProse,
		},
	}
}

func loadLegacyO(path string, dst *OConfig) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var legacy struct {
		Python string            `json:"python"`
		Open   map[string]string `json:"open"`
	}
	if json.Unmarshal(raw, &legacy) == nil {
		dst.Python = legacy.Python
		dst.Open = legacy.Open
	}
}

func loadLegacyGmail(path string, dst *GmailConfig) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var legacy struct {
		Default  string `json:"default"`
		Accounts map[string]struct {
			Email           string `json:"email"`
			Name            string `json:"name"`
			CredentialsFile string `json:"credentials_file"`
			SignatureFile   string `json:"signature_file"`
		} `json:"accounts"`
	}
	if json.Unmarshal(raw, &legacy) != nil {
		return
	}
	dst.DefaultPreset = legacy.Default
	if len(legacy.Accounts) == 0 {
		return
	}
	dst.Accounts = make(map[string]GmailAccount, len(legacy.Accounts))
	for k, a := range legacy.Accounts {
		dst.Accounts[k] = GmailAccount{
			Email:           a.Email,
			Name:            a.Name,
			CredentialsName: filepath.Base(a.CredentialsFile),
			Signature:       filepath.Base(a.SignatureFile),
		}
	}
}

func loadLegacyGCal(path string, dst *GCalConfig) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var legacy struct {
		Default  string `json:"default"`
		Accounts map[string]struct {
			Email            string `json:"email"`
			CalendarID       string `json:"calendar_id"`
			ClientSecretFile string `json:"client_secret_file"`
		} `json:"accounts"`
	}
	if json.Unmarshal(raw, &legacy) != nil {
		return
	}
	dst.DefaultAccount = legacy.Default
	if len(legacy.Accounts) == 0 {
		return
	}
	dst.Accounts = make(map[string]GCalAccount, len(legacy.Accounts))
	for k, a := range legacy.Accounts {
		dst.Accounts[k] = GCalAccount{
			Email:           a.Email,
			CalendarID:      a.CalendarID,
			CredentialsName: filepath.Base(a.ClientSecretFile),
		}
	}
}

func migrateK2SO(layout paths.Layout, force bool, rep *MigrateReport) error {
	cfg := K2SOConfig{Version: 1, Crypt: "nebula", Nebula: "nebula"}
	candidates := []string{
		filepath.Join(layout.Home, ".config", "k2so", "config.toml"),
		filepath.Join(layout.Home, ".config", "c3po", "harness", "config.toml"),
	}
	for _, cand := range candidates {
		raw, err := os.ReadFile(cand)
		if err != nil {
			continue
		}
		var legacy struct {
			Crypt  string   `toml:"crypt"`
			Nebula string   `toml:"nebula"`
			Checks []string `toml:"checks"`
			Spawn  struct {
				Depth  int `toml:"depth"`
				FanOut int `toml:"fan_out"`
				Budget int `toml:"budget"`
			} `toml:"spawn"`
			Tasks []struct {
				Name   string   `toml:"name"`
				Repo   string   `toml:"repo"`
				Agents []string `toml:"agents"`
			} `toml:"task"`
			Launcher struct {
				Path string `toml:"path"`
			} `toml:"launcher"`
			Tesseract struct {
				Run   []string `toml:"run"`
				Stage []string `toml:"stage"`
			} `toml:"tesseract"`
		}
		if _, err := toml.Decode(string(raw), &legacy); err == nil {
			if legacy.Crypt != "" {
				cfg.Crypt = legacy.Crypt
			}
			if legacy.Nebula != "" {
				cfg.Nebula = legacy.Nebula
			}
			cfg.Checks = legacy.Checks
			cfg.Spawn = K2SOSpawnLimits{Depth: legacy.Spawn.Depth, FanOut: legacy.Spawn.FanOut, Budget: legacy.Spawn.Budget}
			cfg.Launcher.Path = legacy.Launcher.Path
			cfg.Ship = K2SOShipPolicy{Run: legacy.Tesseract.Run, Stage: legacy.Tesseract.Stage}
			for _, t := range legacy.Tasks {
				cfg.Tasks = append(cfg.Tasks, K2SOTask{Name: t.Name, Repo: t.Repo, Agents: t.Agents})
			}
		}
		break
	}
	return writeYAMLIfNeeded(layout.BotConfig(paths.BotK2SO), cfg, force, rep)
}

func migrateC3PO(layout paths.Layout, force bool, rep *MigrateReport) error {
	return writeYAMLIfNeeded(layout.BotConfig(paths.BotC3PO), DefaultC3POConfig(), force, rep)
}

func migrateL337(layout paths.Layout, force bool, rep *MigrateReport) error {
	cfg := DefaultL337Config()
	legacyPath := filepath.Join(layout.Home, ".config", "l337", "config.toml")
	if raw, err := os.ReadFile(legacyPath); err == nil {
		var legacy struct {
			DataDir            string `toml:"data_dir"`
			DBPath             string `toml:"db_path"`
			Bucket             string `toml:"bucket"`
			LocalOnly          bool   `toml:"local_only"`
			WorkerCmd          string `toml:"worker_cmd"`
			WorkerEffort       string `toml:"worker_effort"`
			WorkerTimeout      int    `toml:"worker_timeout_seconds"`
			IndexMaxBytes      int    `toml:"index_max_bytes"`
			DreamMinObs        int    `toml:"dream_min_observations"`
			DreamMinHours      int    `toml:"dream_min_hours"`
			HarvestMaxAgeHours int    `toml:"harvest_max_age_hours"`
			HarvestMaxSessions int    `toml:"harvest_max_sessions"`
		}
		if _, err := toml.Decode(string(raw), &legacy); err == nil {
			if legacy.DataDir != "" {
				cfg.DataDir = legacy.DataDir
			}
			if legacy.DBPath != "" {
				cfg.DBPath = legacy.DBPath
			}
			if legacy.Bucket != "" {
				cfg.Bucket = legacy.Bucket
			}
			cfg.LocalOnly = legacy.LocalOnly
			if legacy.WorkerCmd != "" {
				cfg.WorkerCmd = legacy.WorkerCmd
			}
			if legacy.WorkerEffort != "" {
				cfg.WorkerEffort = legacy.WorkerEffort
			}
			if legacy.WorkerTimeout > 0 {
				cfg.WorkerTimeout = legacy.WorkerTimeout
			}
			if legacy.IndexMaxBytes > 0 {
				cfg.IndexMaxBytes = legacy.IndexMaxBytes
			}
			if legacy.DreamMinObs > 0 {
				cfg.DreamMinObs = legacy.DreamMinObs
			}
			if legacy.DreamMinHours > 0 {
				cfg.DreamMinHours = legacy.DreamMinHours
			}
			if legacy.HarvestMaxAgeHours > 0 {
				cfg.HarvestMaxAgeHours = legacy.HarvestMaxAgeHours
			}
			if legacy.HarvestMaxSessions > 0 {
				cfg.HarvestMaxSessions = legacy.HarvestMaxSessions
			}
		}
	}
	return writeYAMLIfNeeded(layout.BotConfig(paths.BotL337), cfg, force, rep)
}

func migrateR3X(layout paths.Layout, force bool, rep *MigrateReport) error {
	cfg := DefaultR3XConfig()
	candidates := []string{
		filepath.Join(layout.Home, ".config", "r2d2", "musica", "config.json"),
		filepath.Join(layout.Home, ".config", "musica", "config.json"),
	}
	for _, cand := range candidates {
		raw, err := os.ReadFile(cand)
		if err != nil {
			continue
		}
		var legacy struct {
			MusicDir string `json:"music_dir"`
			FPS      int    `json:"fps"`
		}
		if json.Unmarshal(raw, &legacy) == nil {
			if strings.TrimSpace(legacy.MusicDir) != "" {
				cfg.MusicDir = legacy.MusicDir
			}
			if legacy.FPS > 0 {
				cfg.FPS = legacy.FPS
			}
		}
		break
	}
	return writeYAMLIfNeeded(layout.BotConfig(paths.BotR3X), cfg, force, rep)
}

func migrateSecrets(layout paths.Layout, force bool, rep *MigrateReport) error {
	r2Sec := layout.BotSecretsDir(paths.BotR2D2)
	c3poCfg := filepath.Join(layout.Home, ".config", "c3po")
	c3poData := filepath.Join(layout.Home, ".local", "share", "c3po")

	dirCopies := [][2]string{
		{filepath.Join(c3poCfg, "gmail", "credentials"), filepath.Join(r2Sec, "gmail", "credentials")},
		{filepath.Join(c3poData, "gmail", "tokens"), filepath.Join(r2Sec, "gmail", "tokens")},
		{filepath.Join(c3poCfg, "gcal", "credentials"), filepath.Join(r2Sec, "gcal", "credentials")},
		{filepath.Join(c3poData, "gcal", "tokens"), filepath.Join(r2Sec, "gcal", "tokens")},
	}
	for _, pair := range dirCopies {
		if err := copyOptionalDir(pair[0], pair[1], 0o600, force, &rep.Secrets); err != nil {
			return err
		}
	}
	fileCopies := [][2]string{
		{filepath.Join(c3poCfg, "pass", "service-account-token"), filepath.Join(r2Sec, "pass", "service-account-token")},
		{filepath.Join(c3poCfg, "slack", "config.json"), filepath.Join(r2Sec, "slack", "config.json")},
	}
	for _, pair := range fileCopies {
		if err := copyOptionalFile(pair[0], pair[1], 0o600, force, &rep.Secrets); err != nil {
			return err
		}
	}
	return nil
}

func copyOptionalDir(srcDir, dstDir string, mode fs.FileMode, force bool, record *[]string) error {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read %s: %w", srcDir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if err := copyOptionalFile(filepath.Join(srcDir, entry.Name()), filepath.Join(dstDir, entry.Name()), mode, force, record); err != nil {
			return err
		}
	}
	return nil
}

func copyOptionalFile(src, dst string, mode fs.FileMode, force bool, record *[]string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read %s: %w", src, err)
	}
	if !force {
		if _, err := os.Stat(dst); err == nil {
			return nil
		}
	}
	dirMode := fs.FileMode(0o755)
	if mode&0o077 == 0 {
		dirMode = 0o700
	}
	if err := os.MkdirAll(filepath.Dir(dst), dirMode); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(dst), err)
	}
	if err := os.WriteFile(dst, data, mode); err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	*record = append(*record, dst)
	return nil
}
