// Package paths is the single owner of Millennium Falcon (~/.mf) directory
// layout resolution across the ship core, cockpit, and all four bots.
package paths

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Bot is the closed set of shipboard bot identifiers.
type Bot string

const (
	BotR2D2 Bot = "r2d2"
	BotK2SO Bot = "k2so"
	BotC3PO Bot = "c3po"
	BotR3X  Bot = "r3x"
	BotL337 Bot = "l337"
)

// AllBots returns every valid shipboard bot in canonical order.
func AllBots() []Bot {
	return []Bot{BotR2D2, BotK2SO, BotC3PO, BotR3X, BotL337}
}

// ParseBot validates a bot identifier.
func ParseBot(raw string) (Bot, bool) {
	switch Bot(strings.ToLower(strings.TrimSpace(raw))) {
	case BotR2D2:
		return BotR2D2, true
	case BotK2SO:
		return BotK2SO, true
	case BotC3PO:
		return BotC3PO, true
	case BotR3X:
		return BotR3X, true
	case BotL337:
		return BotL337, true
	default:
		return "", false
	}
}

// Layout describes the resolved filesystem roots for one Millennium Falcon
// installation. Pass Layout explicitly instead of consulting globals.
type Layout struct {
	Home    string
	Root    string
	Runtime string
}

// Resolve builds the Layout for home. When MF_ROOT is set and home matches
// the process home (or is empty), MF_ROOT overrides ~/.mf so tests and
// isolated environments stay self-contained.
func Resolve(home string) Layout {
	envHome, _ := os.UserHomeDir()
	useEnv := home == "" || home == envHome
	if home == "" {
		home = envHome
	}
	if home == "" {
		home = "."
	}
	root := filepath.Join(home, ".mf")
	if useEnv {
		if override := strings.TrimSpace(os.Getenv("MF_ROOT")); override != "" {
			root = Expand(override, home)
		}
	}
	runtimeDir := ""
	if useEnv {
		if xdg := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR")); xdg != "" && filepath.IsAbs(xdg) {
			runtimeDir = filepath.Join(xdg, "mf")
		}
	}
	if runtimeDir == "" {
		runtimeDir = filepath.Join(os.TempDir(), fmt.Sprintf("mf-%d", os.Getuid()))
	}
	return Layout{
		Home:    home,
		Root:    root,
		Runtime: runtimeDir,
	}
}

// Expand replaces a leading ~ or ~/ with home.
func Expand(raw, home string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "~" {
		return home
	}
	if strings.HasPrefix(trimmed, "~/") {
		return filepath.Join(home, trimmed[2:])
	}
	return trimmed
}

func (l Layout) BinDir() string          { return filepath.Join(l.Root, "bin") }
func (l Layout) AppDir() string          { return filepath.Join(l.Root, "app") }
func (l Layout) RigDir() string          { return filepath.Join(l.Root, "rig") }
func (l Layout) ConfigDir() string       { return filepath.Join(l.Root, "config") }
func (l Layout) ShipConfig() string      { return filepath.Join(l.ConfigDir(), "ship.yaml") }
func (l Layout) BotsConfigDir() string   { return filepath.Join(l.ConfigDir(), "bots") }
func (l Layout) BotConfigDir(b Bot) string { return filepath.Join(l.BotsConfigDir(), string(b)) }
func (l Layout) BotConfig(b Bot) string  { return filepath.Join(l.BotConfigDir(b), "config.yaml") }
func (l Layout) SecretsDir() string      { return filepath.Join(l.Root, "secrets") }
func (l Layout) BotSecretsDir(b Bot) string {
	return filepath.Join(l.SecretsDir(), string(b))
}
func (l Layout) StateDir() string        { return filepath.Join(l.Root, "state") }
func (l Layout) BotStateDir(b Bot) string { return filepath.Join(l.StateDir(), string(b)) }
func (l Layout) CockpitConfigDir() string { return filepath.Join(l.ConfigDir(), "cockpit") }
func (l Layout) CockpitStateDir() string  { return filepath.Join(l.StateDir(), "cockpit") }
func (l Layout) RuntimeDir() string      { return l.Runtime }
