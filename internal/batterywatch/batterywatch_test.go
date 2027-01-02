package batterywatch

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeSupply(t *testing.T, root, name string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for k, v := range files {
		if err := os.WriteFile(filepath.Join(dir, k), []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReadPowerStateAndThreshold(t *testing.T) {
	// Desktop host: no BAT* -> never triggers shutdown.
	desktopDir := t.TempDir()
	st := ReadPowerState(desktopDir)
	if st.HasBattery || st.ShouldShutdown(DefaultThreshold) {
		t.Fatalf("desktop state = %+v", st)
	}

	// Discharging at 6%: above threshold.
	dir := t.TempDir()
	writeSupply(t, dir, "AC", map[string]string{"type": "Mains", "online": "0"})
	writeSupply(t, dir, "BAT0", map[string]string{"capacity": "6", "status": "Discharging"})
	st = ReadPowerState(dir)
	if !st.HasBattery || st.Charging || st.Capacity != 6 || st.ShouldShutdown(DefaultThreshold) {
		t.Fatalf("6%% discharging state = %+v", st)
	}

	// Discharging at 5%: triggers shutdown.
	writeSupply(t, dir, "BAT0", map[string]string{"capacity": "5", "status": "Discharging"})
	st = ReadPowerState(dir)
	if !st.ShouldShutdown(DefaultThreshold) {
		t.Fatalf("5%% discharging should trigger shutdown: %+v", st)
	}

	// Charging at 4% (Mains online): does not trigger shutdown.
	writeSupply(t, dir, "AC", map[string]string{"type": "Mains", "online": "1"})
	writeSupply(t, dir, "BAT0", map[string]string{"capacity": "4", "status": "Charging"})
	st = ReadPowerState(dir)
	if !st.Charging || st.ShouldShutdown(DefaultThreshold) {
		t.Fatalf("4%% charging should not trigger shutdown: %+v", st)
	}

	// Mains absent, status Charging at 3%: does not trigger shutdown.
	noMains := t.TempDir()
	writeSupply(t, noMains, "BAT0", map[string]string{"capacity": "3", "status": "Charging"})
	st = ReadPowerState(noMains)
	if !st.Charging || st.ShouldShutdown(DefaultThreshold) {
		t.Fatalf("no-mains charging should not trigger shutdown: %+v", st)
	}
}

func TestWatcherSingleFlightAndRearm(t *testing.T) {
	dir := t.TempDir()
	writeSupply(t, dir, "AC", map[string]string{"type": "Mains", "online": "0"})
	writeSupply(t, dir, "BAT0", map[string]string{"capacity": "5", "status": "Discharging"})

	calls := 0
	var gotCap int
	w := New(Options{
		PowerSupplyDir: dir,
		Shutdown: func(capacity int, stillCritical func() bool) (bool, error) {
			calls++
			gotCap = capacity
			if !stillCritical() {
				t.Fatal("stillCritical() = false, want true")
			}
			return true, nil
		},
	})

	if err := w.Step(); err != nil {
		t.Fatalf("Step 1 error = %v", err)
	}
	if calls != 1 || gotCap != 5 {
		t.Fatalf("calls=%d cap=%d, want 1 and 5", calls, gotCap)
	}

	// Repeated poll while still critical does not double-fire.
	if err := w.Step(); err != nil {
		t.Fatalf("Step 2 error = %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls=%d after duplicate step, want 1", calls)
	}

	// Charger plugged in -> re-arms.
	writeSupply(t, dir, "AC", map[string]string{"type": "Mains", "online": "1"})
	if err := w.Step(); err != nil {
		t.Fatalf("Step 3 error = %v", err)
	}

	// Unplugged again at 4% -> fires again.
	writeSupply(t, dir, "AC", map[string]string{"type": "Mains", "online": "0"})
	writeSupply(t, dir, "BAT0", map[string]string{"capacity": "4", "status": "Discharging"})
	if err := w.Step(); err != nil {
		t.Fatalf("Step 4 error = %v", err)
	}
	if calls != 2 || gotCap != 4 {
		t.Fatalf("calls=%d cap=%d after re-arm, want 2 and 4", calls, gotCap)
	}
}

func TestWatcherRearmsOnCancelledOrFailedShutdown(t *testing.T) {
	dir := t.TempDir()
	writeSupply(t, dir, "AC", map[string]string{"type": "Mains", "online": "0"})
	writeSupply(t, dir, "BAT0", map[string]string{"capacity": "5", "status": "Discharging"})

	attempt := 0
	var errOut bytes.Buffer
	w := New(Options{
		PowerSupplyDir: dir,
		ErrOut:         &errOut,
		Shutdown: func(capacity int, stillCritical func() bool) (bool, error) {
			attempt++
			switch attempt {
			case 1:
				// Simulate charger plugged in mid-save -> cancelled.
				return false, nil
			case 2:
				// Simulate transient error -> should retry next tick.
				return false, errors.New("boom")
			default:
				return true, nil
			}
		},
	})

	if err := w.Step(); err != nil {
		t.Fatalf("Step 1 error = %v", err)
	}
	if err := w.Step(); err == nil {
		t.Fatal("Step 2 expected error, got nil")
	}
	if err := w.Step(); err != nil {
		t.Fatalf("Step 3 error = %v", err)
	}
	if attempt != 3 {
		t.Fatalf("attempt = %d, want 3", attempt)
	}
}
