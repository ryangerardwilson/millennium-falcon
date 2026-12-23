package memory

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

const (
	DefaultBucket          = "l337"
	InternalSentinel       = "<!-- l337:internal -->"
	DefaultIndexMaxByte    = 6000
	DefaultDreamMinObs     = 5
	DefaultDreamMinHrs     = 12
	DefaultHarvestMaxAgeH  = 120
	DefaultHarvestMaxBatch = 10
)

// Config controls l337 paths, sync, worker invocation, and dream gates.
type Config struct {
	HomeDir            string `toml:"-"`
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

// LoadConfig loads ~/.config/l337/config.toml (if present) and applies
// environment overrides and defaults.
func LoadConfig() (Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
	return LoadConfigForHome(home)
}

// LoadConfigForHome loads config relative to an explicit home directory.
func LoadConfigForHome(home string) (Config, error) {
	cfg := Config{
		HomeDir:            home,
		Bucket:             DefaultBucket,
		WorkerCmd:          "agy",
		WorkerEffort:       "low",
		WorkerTimeout:      120,
		IndexMaxBytes:      DefaultIndexMaxByte,
		DreamMinObs:        DefaultDreamMinObs,
		DreamMinHours:      DefaultDreamMinHrs,
		HarvestMaxAgeHours: DefaultHarvestMaxAgeH,
		HarvestMaxSessions: DefaultHarvestMaxBatch,
	}
	if err := loadFromYAMLOrTOML(home, &cfg); err != nil {
		return Config{}, err
	}
	applyEnvDefaults(&cfg, home)
	return cfg, nil
}

func configFilePath(home string) string {
	if p := strings.TrimSpace(os.Getenv("L337_CONFIG")); p != "" {
		return p
	}
	xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
	}
	return filepath.Join(xdg, "l337", "config.toml")
}

func applyEnvDefaults(cfg *Config, home string) {
	if v := strings.TrimSpace(os.Getenv("L337_DATA_DIR")); v != "" {
		cfg.DataDir = v
	}
	if cfg.DataDir == "" {
		xdgData := strings.TrimSpace(os.Getenv("XDG_DATA_HOME"))
		if xdgData == "" {
			xdgData = filepath.Join(home, ".local", "share")
		}
		cfg.DataDir = filepath.Join(xdgData, "l337")
	}
	if v := strings.TrimSpace(os.Getenv("L337_DB")); v != "" {
		cfg.DBPath = v
	}
	if cfg.DBPath == "" {
		cfg.DBPath = filepath.Join(cfg.DataDir, "l337.sqlite")
	}
	if v := strings.TrimSpace(os.Getenv("L337_BUCKET")); v != "" {
		cfg.Bucket = v
	}
	if v := strings.TrimSpace(os.Getenv("L337_LOCAL")); v == "1" || strings.EqualFold(v, "true") {
		cfg.LocalOnly = true
	}
	if v := strings.TrimSpace(os.Getenv("L337_WORKER_CMD")); v != "" {
		cfg.WorkerCmd = v
	}
	if cfg.IndexMaxBytes <= 0 {
		cfg.IndexMaxBytes = DefaultIndexMaxByte
	}
	if cfg.DreamMinObs <= 0 {
		cfg.DreamMinObs = DefaultDreamMinObs
	}
	if cfg.DreamMinHours <= 0 {
		cfg.DreamMinHours = DefaultDreamMinHrs
	}
	if cfg.WorkerTimeout <= 0 {
		cfg.WorkerTimeout = 120
	}
	if cfg.HarvestMaxAgeHours <= 0 {
		cfg.HarvestMaxAgeHours = DefaultHarvestMaxAgeH
	}
	if cfg.HarvestMaxSessions <= 0 {
		cfg.HarvestMaxSessions = DefaultHarvestMaxBatch
	}
}

// StoreDir returns the local Markdown mirror root.
func (c Config) StoreDir() string {
	return filepath.Join(c.DataDir, "store")
}

// WorkerTimeoutDuration returns the timeout for a single worker call.
func (c Config) WorkerTimeoutDuration() time.Duration {
	return time.Duration(c.WorkerTimeout) * time.Second
}

func loadFromYAMLOrTOML(home string, cfg *Config) error {
	if os.Getenv("L337_CONFIG") == "" {
		xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
		if xdg == "" || filepath.Clean(xdg) == filepath.Join(home, ".config") {
			layout := paths.Resolve(home)
			mfPath := layout.BotConfig(paths.BotL337)
			if _, err := os.Stat(mfPath); err == nil {
				ycfg, err := coreconfig.LoadL337(layout)
				if err != nil {
					return err
				}
				applyYAMLConfig(ycfg, cfg)
				return nil
			}
		}
	}
	cfgPath := configFilePath(home)
	if data, err := os.ReadFile(cfgPath); err == nil {
		if _, err := toml.Decode(string(data), cfg); err != nil {
			return err
		}
	}
	return nil
}

func applyYAMLConfig(src coreconfig.L337Config, dst *Config) {
	if src.DataDir != "" {
		dst.DataDir = src.DataDir
	}
	if src.DBPath != "" {
		dst.DBPath = src.DBPath
	}
	if src.Bucket != "" {
		dst.Bucket = src.Bucket
	}
	dst.LocalOnly = src.LocalOnly
	if src.WorkerCmd != "" {
		dst.WorkerCmd = src.WorkerCmd
	}
	if src.WorkerEffort != "" {
		dst.WorkerEffort = src.WorkerEffort
	}
	if src.WorkerTimeout > 0 {
		dst.WorkerTimeout = src.WorkerTimeout
	}
	if src.IndexMaxBytes > 0 {
		dst.IndexMaxBytes = src.IndexMaxBytes
	}
	if src.DreamMinObs > 0 {
		dst.DreamMinObs = src.DreamMinObs
	}
	if src.DreamMinHours > 0 {
		dst.DreamMinHours = src.DreamMinHours
	}
	if src.HarvestMaxAgeHours > 0 {
		dst.HarvestMaxAgeHours = src.HarvestMaxAgeHours
	}
	if src.HarvestMaxSessions > 0 {
		dst.HarvestMaxSessions = src.HarvestMaxSessions
	}
}
