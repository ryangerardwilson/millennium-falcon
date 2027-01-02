// Package batterywatch monitors /sys/class/power_supply and triggers a bounded
// safe shutdown when a laptop battery drops to or below the critical threshold
// while not charging.
package batterywatch

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultThreshold is the battery percentage at or below which an unplugged
	// laptop triggers an emergency safe shutdown.
	DefaultThreshold = 5
	// DefaultInterval is how often the watcher checks /sys/class/power_supply.
	DefaultInterval = 5 * time.Second
	// DefaultPowerSupplyDir is the standard Linux sysfs power supply path.
	DefaultPowerSupplyDir = "/sys/class/power_supply"
)

// PowerState captures the current battery and charger status from sysfs.
type PowerState struct {
	HasBattery    bool
	Capacity      int
	BatteryStatus string
	OnAC          bool
	Charging      bool
}

// ShouldShutdown reports whether state is at or below threshold while not charging.
func (s PowerState) ShouldShutdown(threshold int) bool {
	return s.HasBattery && !s.Charging && s.Capacity <= threshold
}

// DefaultDir returns POWER_SUPPLY_DIR when set, else /sys/class/power_supply.
func DefaultDir() string {
	if v := strings.TrimSpace(os.Getenv("POWER_SUPPLY_DIR")); v != "" {
		return v
	}
	return DefaultPowerSupplyDir
}

// ReadPowerState reads battery capacity, status, and AC online status from dir.
func ReadPowerState(dir string) PowerState {
	if strings.TrimSpace(dir) == "" {
		dir = DefaultDir()
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return PowerState{OnAC: true, Charging: true}
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)

	var state PowerState
	hasMains := false
	mainsOnline := false

	for _, name := range names {
		supply := filepath.Join(dir, name)
		if strings.HasPrefix(name, "BAT") && !state.HasBattery {
			if capVal, ok := readInt(filepath.Join(supply, "capacity")); ok {
				state.HasBattery = true
				state.Capacity = capVal
				state.BatteryStatus = readTrimmed(filepath.Join(supply, "status"))
			}
		}
		if strings.EqualFold(readTrimmed(filepath.Join(supply, "type")), "Mains") {
			if online := readTrimmed(filepath.Join(supply, "online")); online != "" {
				hasMains = true
				if online == "1" {
					mainsOnline = true
				}
			}
		}
	}

	if !state.HasBattery {
		state.OnAC = true
		state.Charging = true
		return state
	}

	statusLower := strings.ToLower(state.BatteryStatus)
	if hasMains {
		state.OnAC = mainsOnline
	} else {
		state.OnAC = statusLower != "discharging"
	}
	state.Charging = state.OnAC || statusLower == "charging" || statusLower == "full"
	return state
}

// Options configures a battery Watcher.
type Options struct {
	PowerSupplyDir string
	Threshold      int
	Interval       time.Duration
	Shutdown       func(capacity int, stillCritical func() bool) (poweredOff bool, err error)
	ErrOut         io.Writer
}

// Watcher evaluates battery state and ensures emergency shutdown fires once
// per critical-battery episode.
type Watcher struct {
	opts      Options
	triggered bool
}

// New constructs a Watcher with defaults filled in.
func New(opts Options) *Watcher {
	if strings.TrimSpace(opts.PowerSupplyDir) == "" {
		opts.PowerSupplyDir = DefaultDir()
	}
	if opts.Threshold <= 0 {
		opts.Threshold = DefaultThreshold
	}
	if opts.Interval <= 0 {
		opts.Interval = DefaultInterval
	}
	return &Watcher{opts: opts}
}

// Step performs one battery check and triggers Shutdown if critical and not charging.
func (w *Watcher) Step() error {
	state := ReadPowerState(w.opts.PowerSupplyDir)
	if !state.ShouldShutdown(w.opts.Threshold) {
		w.triggered = false
		return nil
	}
	if w.triggered || w.opts.Shutdown == nil {
		return nil
	}
	w.triggered = true
	stillCritical := func() bool {
		return ReadPowerState(w.opts.PowerSupplyDir).ShouldShutdown(w.opts.Threshold)
	}
	poweredOff, err := w.opts.Shutdown(state.Capacity, stillCritical)
	if err != nil {
		w.triggered = false
		if w.opts.ErrOut != nil {
			fmt.Fprintf(w.opts.ErrOut, "mf watch battery: %v\n", err)
		}
		return err
	}
	if !poweredOff {
		w.triggered = false
	}
	return nil
}

// Run polls battery state until ctx is cancelled.
func Run(ctx context.Context, opts Options) error {
	w := New(opts)
	_ = w.Step()
	ticker := time.NewTicker(w.opts.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			_ = w.Step()
		}
	}
}

func readTrimmed(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func readInt(path string) (int, bool) {
	s := readTrimmed(path)
	if s == "" {
		return 0, false
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return v, true
}
