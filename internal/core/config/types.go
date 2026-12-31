// Package config is the single owner of Millennium Falcon's secret-free YAML
// configuration under ~/.mf/config/ (ship.yaml and bots/<bot>/config.yaml).
package config

// ShipConfig is ~/.mf/config/ship.yaml.
type ShipConfig struct {
	Version int           `yaml:"version,omitempty"`
	Desks   []DeskConfig  `yaml:"desks,omitempty"`
	Plugins []string      `yaml:"plugins,omitempty"`
	Slack   SlackBarCfg   `yaml:"slack,omitempty"`
	KM      KMConfig      `yaml:"km"`
	Cockpit CockpitConfig `yaml:"cockpit,omitempty"`
}

// DeskConfig describes one managed workspace desk on the ship.
type DeskConfig struct {
	ID               string   `yaml:"id,omitempty" json:"id,omitempty"`
	Title            string   `yaml:"title,omitempty" json:"title,omitempty"`
	Name             string   `yaml:"name,omitempty" json:"name,omitempty"`
	Workspace        int      `yaml:"workspace,omitempty" json:"workspace,omitempty"`
	Apps             []string `yaml:"apps,omitempty" json:"apps,omitempty"`
	SlackPreset      string   `yaml:"slack_preset,omitempty" json:"slack_preset,omitempty"`
	ClickUpTokenEnv  string   `yaml:"clickup_token_env,omitempty" json:"clickup_token_env,omitempty"`
	ClickUpOp        string   `yaml:"clickup_op,omitempty" json:"clickup_op,omitempty"`
	ClickUpWorkspace string   `yaml:"clickup_workspace,omitempty" json:"clickup_workspace,omitempty"`
}

// SlackBarCfg configures the ship's Slack top-bar refresher.
type SlackBarCfg struct {
	Model   string `yaml:"model,omitempty"`
	Refresh string `yaml:"refresh,omitempty"`
	Browser string `yaml:"browser,omitempty"`
	Grok    string `yaml:"grok,omitempty"`
}

// KMConfig holds keyd sticky-keys configuration editable from Cockpit.
type KMConfig struct {
	StickyKeysConfig string `yaml:"sticky_keys_config,omitempty"`
	Enabled          bool   `yaml:"enabled"`
}

// CockpitConfig holds operator TUI preferences.
type CockpitConfig struct {
	Editor string `yaml:"editor,omitempty"`
}

// R2D2Config is ~/.mf/config/bots/r2d2/config.yaml.
type R2D2Config struct {
	Version int            `yaml:"version,omitempty"`
	AST     ASTConfig      `yaml:"ast,omitempty"`
	Gmail   GmailConfig    `yaml:"gmail,omitempty"`
	GCal    GCalConfig     `yaml:"gcal,omitempty"`
	Slack   SlackBotConfig `yaml:"slack,omitempty"`
	Looptab LooptabConfig  `yaml:"looptab,omitempty"`
	O       OConfig        `yaml:"o,omitempty"`
	Pass    PassConfig     `yaml:"pass,omitempty"`
}

// ASTConfig holds the global r2d2 ast boundary policy.
type ASTConfig struct {
	Version       int            `yaml:"version,omitempty"`
	ThresholdLOC  int            `yaml:"threshold_loc,omitempty"`
	Include       []string       `yaml:"include,omitempty"`
	Exclude       []string       `yaml:"exclude,omitempty"`
	Prose         []string       `yaml:"prose,omitempty"`
	Enforcement   ASTEnforcement `yaml:"enforcement,omitempty"`
	CacheDir      string         `yaml:"cache_dir,omitempty"`
	Generators    []string       `yaml:"generators,omitempty"`
	MaxMapEntries int            `yaml:"max_map_entries,omitempty"`
	MaxCC         int            `yaml:"max_cc,omitempty"`
}

// ASTEnforcement holds hook enforcement parameters.
type ASTEnforcement struct {
	Mode                   string `yaml:"mode,omitempty"`
	DenyWholeFileRead      bool   `yaml:"deny_whole_file_read,omitempty"`
	RequireHashBeforePatch bool   `yaml:"require_hash_before_patch,omitempty"`
	MaxReadLines           int    `yaml:"max_read_lines,omitempty"`
	MaxSearchHits          int    `yaml:"max_search_hits,omitempty"`
	CountProse             bool   `yaml:"count_prose,omitempty"`
}

// GmailConfig holds non-secret Gmail preset definitions. OAuth credentials and
// tokens live in ~/.mf/secrets/r2d2/gmail/ or nebula crypt.
type GmailConfig struct {
	DefaultPreset string                  `yaml:"default_preset,omitempty"`
	Accounts      map[string]GmailAccount `yaml:"accounts,omitempty"`
	Background    GmailBackgroundConfig   `yaml:"background,omitempty"`
}

// GmailBackgroundConfig configures the standalone mf-gmail systemd timer
// (independent of Looptab).
type GmailBackgroundConfig struct {
	Enabled     *bool  `yaml:"enabled,omitempty"`
	Interval    string `yaml:"interval,omitempty"`
	OnCalendar  string `yaml:"on_calendar,omitempty"`
	OnBootDelay string `yaml:"on_boot_delay,omitempty"`
	Mode        string `yaml:"mode,omitempty"`
}

// Effective resolves defaults for GmailBackgroundConfig.
func (g GmailBackgroundConfig) Effective() (enabled bool, interval, onCalendar, bootDelay, mode string) {
	enabled = true
	if g.Enabled != nil {
		enabled = *g.Enabled
	}
	interval = g.Interval
	if interval == "" {
		interval = "1h"
	}
	onCalendar = g.OnCalendar
	bootDelay = g.OnBootDelay
	if bootDelay == "" {
		bootDelay = "5m"
	}
	mode = g.Mode
	if mode == "" {
		mode = "spam_clean"
	}
	return enabled, interval, onCalendar, bootDelay, mode
}

// GmailAccount describes one Gmail preset without secrets.
type GmailAccount struct {
	Email           string `yaml:"email"`
	Name            string `yaml:"name,omitempty"`
	CredentialsName string `yaml:"credentials_name,omitempty"`
	Signature       string `yaml:"signature,omitempty"`
}

// GCalConfig holds non-secret Google Calendar preset definitions.
type GCalConfig struct {
	DefaultAccount string                 `yaml:"default_account,omitempty"`
	Accounts       map[string]GCalAccount `yaml:"accounts,omitempty"`
}

// GCalAccount describes one calendar preset without secrets.
type GCalAccount struct {
	Email           string `yaml:"email"`
	CalendarID      string `yaml:"calendar_id,omitempty"`
	CredentialsName string `yaml:"credentials_name,omitempty"`
}

// SlackBotConfig holds non-secret Slack workspace descriptors; tokens are
// resolved via nebula crypt or ~/.mf/secrets/r2d2/slack/.
type SlackBotConfig struct {
	Workspaces map[string]SlackWorkspace `yaml:"workspaces,omitempty"`
}

// SlackWorkspace describes one Slack workspace without embedding tokens.
type SlackWorkspace struct {
	Name      string `yaml:"name"`
	UserID    string `yaml:"user_id,omitempty"`
	Vault     string `yaml:"vault,omitempty"`
	TokenItem string `yaml:"token_item,omitempty"`
}

// LooptabConfig holds scheduler preferences and registered job file names.
type LooptabConfig struct {
	Timezone string            `yaml:"timezone,omitempty"`
	Jobs     map[string]string `yaml:"jobs,omitempty"`
}

// OConfig holds file-navigator (`o`) preferences.
type OConfig struct {
	Python string            `yaml:"python,omitempty"`
	Open   map[string]string `yaml:"open,omitempty"`
}

// PassConfig holds 1Password vault references (never the token itself).
type PassConfig struct {
	DefaultVault string `yaml:"default_vault,omitempty"`
}

// K2SOConfig is ~/.mf/config/bots/k2so/config.yaml.
type K2SOConfig struct {
	Version  int                 `yaml:"version,omitempty"`
	Crypt    string              `yaml:"crypt,omitempty"`
	Nebula   string              `yaml:"nebula,omitempty"`
	Checks   []string            `yaml:"checks,omitempty"`
	Spawn    K2SOSpawnLimits     `yaml:"spawn,omitempty"`
	Agents   map[string]K2SOItem `yaml:"agents,omitempty"`
	Tasks    []K2SOTask          `yaml:"tasks,omitempty"`
	Launcher K2SOLauncher        `yaml:"launcher,omitempty"`
	Ship     K2SOShipPolicy      `yaml:"ship,omitempty"`
	AWS      K2SOAWSPolicy       `yaml:"aws,omitempty"`
}

// K2SOSpawnLimits caps recursive sub-session creation.
type K2SOSpawnLimits struct {
	Depth  int `yaml:"depth,omitempty"`
	FanOut int `yaml:"fan_out,omitempty"`
	Budget int `yaml:"budget,omitempty"`
}

// K2SOItem configures one agent CLI binary and defaults.
type K2SOItem struct {
	Command []string `yaml:"command,omitempty"`
	Model   string   `yaml:"model,omitempty"`
}

// K2SOTask defines one managed repository and its allowed broker rules.
type K2SOTask struct {
	Name    string   `yaml:"name,omitempty"`
	Repo    string   `yaml:"repo"`
	Agents  []string `yaml:"agents,omitempty"`
	Promote []string `yaml:"promote,omitempty"`
}

// K2SOLauncher defines the launcher script relative to home and worktree.
type K2SOLauncher struct {
	Path string `yaml:"path,omitempty"`
}

// K2SOShipPolicy defines allowed immediate vs staged ship desktop commands.
type K2SOShipPolicy struct {
	Run   []string `yaml:"run,omitempty"`
	Stage []string `yaml:"stage,omitempty"`
}

// K2SOAWSPolicy lists allowed AWS CLI patterns for confined sessions.
type K2SOAWSPolicy struct {
	Allow []string `yaml:"allow,omitempty"`
}

// C3POConfig is ~/.mf/config/bots/c3po/config.yaml.
type C3POConfig struct {
	Version      int                    `yaml:"version,omitempty"`
	Origin       string                 `yaml:"origin,omitempty"`
	SiteDir      string                 `yaml:"site_dir,omitempty"`
	NebulaUnit   string                 `yaml:"nebula_unit,omitempty"`
	TokenVault   string                 `yaml:"token_vault,omitempty"`
	TokenItem    string                 `yaml:"token_item,omitempty"`
	ReleaseNotes C3POReleaseNotesConfig `yaml:"release_notes,omitempty"`
}

// C3POReleaseNotesConfig controls C-3PO's daily engineering release notes pipeline.
type C3POReleaseNotesConfig struct {
	Enabled            *bool              `yaml:"enabled,omitempty"`
	Schedule           string             `yaml:"schedule,omitempty"`
	LookbackHours      int                `yaml:"lookback_hours,omitempty"`
	PublishMode        string             `yaml:"publish_mode,omitempty"`
	MinSignalCommits   int                `yaml:"min_signal_commits,omitempty"`
	MaxArticlesPerRun  int                `yaml:"max_articles_per_run,omitempty"`
	EditorialDir       string             `yaml:"editorial_dir,omitempty"`
	Worker             C3POWorkerConfig   `yaml:"worker,omitempty"`
	OpenSpec           C3POOpenSpecConfig `yaml:"openspec,omitempty"`
	Sources            []C3POGitHubSource `yaml:"sources,omitempty"`
	SkipCommitPatterns []string           `yaml:"skip_commit_patterns,omitempty"`
}

// C3POWorkerConfig configures which AI coding agent CLI authors release notes.
type C3POWorkerConfig struct {
	Cmd            string `yaml:"cmd,omitempty"`
	Model          string `yaml:"model,omitempty"`
	Effort         string `yaml:"effort,omitempty"`
	TimeoutSeconds int    `yaml:"timeout_seconds,omitempty"`
}

// C3POOpenSpecConfig toggles OpenSpec change/spec artifact harvesting.
type C3POOpenSpecConfig struct {
	Enabled *bool `yaml:"enabled,omitempty"`
}

// C3POGitHubSource configures one GitHub token + set of owners to scan for main commits.
type C3POGitHubSource struct {
	Name       string   `yaml:"name"`
	TokenVault string   `yaml:"token_vault,omitempty"`
	TokenItem  string   `yaml:"token_item"`
	Owners     []string `yaml:"owners"`
	Branch     string   `yaml:"branch,omitempty"`
	Visibility string   `yaml:"visibility,omitempty"` // "auto" (default), "public", "abstract"
	Exclude    []string `yaml:"exclude,omitempty"`
}

// Effective resolves default values for C3POReleaseNotesConfig without mutating it.
func (r C3POReleaseNotesConfig) Effective() C3POReleaseNotesConfig {
	out := r
	if out.Enabled == nil {
		t := true
		out.Enabled = &t
	}
	if out.Schedule == "" {
		out.Schedule = "*-*-* 05:00:00"
	}
	if out.LookbackHours <= 0 {
		out.LookbackHours = 24
	}
	if out.PublishMode == "" {
		out.PublishMode = "publish"
	}
	if out.MinSignalCommits <= 0 {
		out.MinSignalCommits = 1
	}
	if out.MaxArticlesPerRun <= 0 {
		out.MaxArticlesPerRun = 1
	}
	if out.Worker.Cmd == "" {
		out.Worker.Cmd = "agy"
	}
	if out.Worker.Effort == "" {
		out.Worker.Effort = "high"
	}
	if out.Worker.TimeoutSeconds <= 0 {
		out.Worker.TimeoutSeconds = 300
	}
	if out.OpenSpec.Enabled == nil {
		t := true
		out.OpenSpec.Enabled = &t
	}
	if len(out.SkipCommitPatterns) == 0 {
		out.SkipCommitPatterns = []string{
			`^chore\(release\):`,
			`^bump version`,
			`^Merge (branch|pull request)`,
			`^wip\b`,
		}
	}
	if len(out.Sources) > 0 {
		sources := make([]C3POGitHubSource, len(out.Sources))
		copy(sources, out.Sources)
		for i := range sources {
			if sources[i].TokenVault == "" {
				sources[i].TokenVault = "Root"
			}
			if sources[i].Branch == "" {
				sources[i].Branch = "main"
			}
			if sources[i].Visibility == "" {
				sources[i].Visibility = "auto"
			}
		}
		out.Sources = sources
	}
	return out
}

// IsEnabled returns whether daily release notes are enabled.
func (r C3POReleaseNotesConfig) IsEnabled() bool {
	if r.Enabled == nil {
		return true
	}
	return *r.Enabled
}

// OpenSpecEnabled returns whether OpenSpec artifact harvesting is enabled.
func (r C3POReleaseNotesConfig) OpenSpecEnabled() bool {
	if r.OpenSpec.Enabled == nil {
		return true
	}
	return *r.OpenSpec.Enabled
}

// R3XConfig is ~/.mf/config/bots/r3x/config.yaml.
type R3XConfig struct {
	Version     int    `yaml:"version,omitempty"`
	MusicDir    string `yaml:"music_dir,omitempty"`
	FPS         int    `yaml:"fps,omitempty"`
	CloudBucket string `yaml:"cloud_bucket,omitempty"`
}

// L337Config is ~/.mf/config/bots/l337/config.yaml.
type L337Config struct {
	Version            int    `yaml:"version,omitempty"`
	DataDir            string `yaml:"data_dir,omitempty"`
	DBPath             string `yaml:"db_path,omitempty"`
	Bucket             string `yaml:"bucket,omitempty"`
	LocalOnly          bool   `yaml:"local_only,omitempty"`
	WorkerCmd          string `yaml:"worker_cmd,omitempty"`
	WorkerEffort       string `yaml:"worker_effort,omitempty"`
	WorkerTimeout      int    `yaml:"worker_timeout_seconds,omitempty"`
	IndexMaxBytes      int    `yaml:"index_max_bytes,omitempty"`
	DreamMinObs        int    `yaml:"dream_min_observations,omitempty"`
	DreamMinHours      int    `yaml:"dream_min_hours,omitempty"`
	HarvestMaxAgeHours int    `yaml:"harvest_max_age_hours,omitempty"`
	HarvestMaxSessions int    `yaml:"harvest_max_sessions,omitempty"`
}

// DefaultShipConfig returns safe defaults for ship.yaml.
func DefaultShipConfig() ShipConfig {
	return ShipConfig{
		Version: 1,
		Slack: SlackBarCfg{
			Refresh: "30m",
			Browser: "/usr/bin/google-chrome-stable",
		},
		KM: KMConfig{
			Enabled: true,
		},
		Cockpit: CockpitConfig{
			Editor: "vim",
		},
	}
}

// DefaultC3POConfig returns safe defaults for c3po/config.yaml.
func DefaultC3POConfig() C3POConfig {
	return C3POConfig{
		Version:    1,
		Origin:     "https://ryangerardwilson.com",
		SiteDir:    "bots/c3po/site",
		NebulaUnit: "rgw",
		TokenVault: "Root",
		TokenItem:  "RGW_API_KEY",
	}
}

// DefaultR3XConfig returns safe defaults for r3x/config.yaml.
func DefaultR3XConfig() R3XConfig {
	return R3XConfig{
		Version:     1,
		MusicDir:    "~/Music",
		FPS:         20,
		CloudBucket: "music",
	}
}

// DefaultL337Config returns safe defaults for l337/config.yaml.
func DefaultL337Config() L337Config {
	return L337Config{
		Version:            1,
		Bucket:             "l337",
		WorkerCmd:          "agy",
		WorkerEffort:       "low",
		WorkerTimeout:      120,
		IndexMaxBytes:      6000,
		DreamMinObs:        5,
		DreamMinHours:      12,
		HarvestMaxAgeHours: 120,
		HarvestMaxSessions: 10,
	}
}
