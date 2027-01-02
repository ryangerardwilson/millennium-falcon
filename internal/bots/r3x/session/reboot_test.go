package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseClockSupportsMinutesAndHours(t *testing.T) {
	if got := parseClock("38:19"); got != 38*time.Minute+19*time.Second {
		t.Fatalf("parseClock(38:19) = %v", got)
	}
	if got := parseClock("180:05"); got != 180*time.Minute+5*time.Second {
		t.Fatalf("parseClock(180:05) = %v", got)
	}
	if got := parseClock("1:02:03"); got != time.Hour+2*time.Minute+3*time.Second {
		t.Fatalf("parseClock(1:02:03) = %v", got)
	}
	if got := parseClock("--:--"); got != 0 {
		t.Fatalf("parseClock(--:--) = %v, want 0", got)
	}
}

func TestSnapshotToFileAndRestorePendingIdempotency(t *testing.T) {
	tmp := t.TempDir()
	track := filepath.Join(tmp, "knights templar.mp3")
	if err := os.WriteFile(track, []byte("fake-mp3"), 0o600); err != nil {
		t.Fatal(err)
	}
	stateFile := filepath.Join(tmp, "state", "musica-resume.json")
	runtimeDir := filepath.Join(tmp, "runtime")
	now := time.Date(2027, 1, 2, 6, 30, 0, 0, time.UTC)

	wantNote := Resume{
		Path:   track,
		Offset: 38*time.Minute + 19*time.Second,
		Paused: false,
		Menu:   true,
	}
	snap, saved, err := snapshotToFile(stateFile, true, now, func() (Resume, bool) {
		return wantNote, true
	})
	if err != nil || !saved || !snap.PendingRestore {
		t.Fatalf("snapshotToFile = (%+v, %v, %v)", snap, saved, err)
	}

	audioWaited := false
	started := 0
	report, err := RestoreFromFile(RestoreOptions{
		PendingOnly: true,
		Path:        stateFile,
		RuntimeDir:  runtimeDir,
		IsServing:   func() bool { return false },
		WaitAudio:   func() { audioWaited = true },
		StartServe:  func() error { started++; return nil },
		WaitReady:   func() error { return nil },
	})
	if err != nil {
		t.Fatalf("RestoreFromFile: %v", err)
	}
	if report.Skipped || report.Path != track || report.Offset != "38:19" || report.Paused {
		t.Fatalf("report = %+v", report)
	}
	if !audioWaited || started != 1 {
		t.Fatalf("audioWaited=%v started=%d", audioWaited, started)
	}

	// Runtime resume note must have been seeded with the exact track/offset/paused.
	seeded, ok := takeResume(runtimeDir)
	if !ok || seeded != wantNote {
		t.Fatalf("seeded runtime resume = (%+v, %v), want %+v", seeded, ok, wantNote)
	}

	// Pending flag must be cleared so a second pending restore skips.
	after, err := LoadRebootSnapshot(stateFile)
	if err != nil || after.PendingRestore {
		t.Fatalf("after restore pending_restore = %v (err=%v), want false", after.PendingRestore, err)
	}
	report2, err := RestoreFromFile(RestoreOptions{
		PendingOnly: true,
		Path:        stateFile,
		RuntimeDir:  runtimeDir,
		IsServing:   func() bool { return false },
		WaitAudio:   func() {},
		StartServe:  func() error { started++; return nil },
		WaitReady:   func() error { return nil },
	})
	if err != nil || !report2.Skipped || started != 1 {
		t.Fatalf("second pending restore = (%+v, %v), started=%d", report2, err, started)
	}
}

func TestSnapshotIdleClearsStalePendingState(t *testing.T) {
	tmp := t.TempDir()
	stateFile := filepath.Join(tmp, "musica-resume.json")
	now := time.Date(2027, 1, 2, 6, 30, 0, 0, time.UTC)

	// Seed an older pending snapshot.
	if err := SaveRebootSnapshot(stateFile, RebootSnapshot{
		Version:        RebootSnapshotVersion,
		CapturedAt:     now,
		PendingRestore: true,
		Resume:         Resume{Path: "/tmp/old.mp3", Offset: time.Minute},
	}); err != nil {
		t.Fatal(err)
	}

	// Snapshot with no live track clears pending_restore.
	_, saved, err := snapshotToFile(stateFile, true, now, func() (Resume, bool) {
		return Resume{}, false
	})
	if err != nil || saved {
		t.Fatalf("idle snapshot = (saved=%v, err=%v)", saved, err)
	}
	loaded, err := LoadRebootSnapshot(stateFile)
	if err != nil || loaded.PendingRestore {
		t.Fatalf("stale pending_restore was not cleared: %+v (err=%v)", loaded, err)
	}
}

func TestRestoreSkipsMissingFileOrAlreadyServing(t *testing.T) {
	tmp := t.TempDir()
	stateFile := filepath.Join(tmp, "musica-resume.json")
	if err := SaveRebootSnapshot(stateFile, RebootSnapshot{
		Version:        RebootSnapshotVersion,
		PendingRestore: true,
		Resume:         Resume{Path: filepath.Join(tmp, "missing.mp3"), Offset: 5 * time.Second},
	}); err != nil {
		t.Fatal(err)
	}

	rep, err := RestoreFromFile(RestoreOptions{
		PendingOnly: true,
		Path:        stateFile,
		RuntimeDir:  filepath.Join(tmp, "run"),
		IsServing:   func() bool { return false },
		WaitAudio:   func() {},
		StartServe:  func() error { t.Fatal("should not start for missing track"); return nil },
		WaitReady:   func() error { return nil },
	})
	if err != nil || !rep.Skipped {
		t.Fatalf("missing track restore = (%+v, %v), want skipped", rep, err)
	}

	// Existing track when serve is already running must also skip.
	track := filepath.Join(tmp, "live.mp3")
	if err := os.WriteFile(track, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SaveRebootSnapshot(stateFile, RebootSnapshot{
		Version:        RebootSnapshotVersion,
		PendingRestore: true,
		Resume:         Resume{Path: track, Offset: 10 * time.Second},
	}); err != nil {
		t.Fatal(err)
	}
	rep2, err := RestoreFromFile(RestoreOptions{
		PendingOnly: true,
		Path:        stateFile,
		RuntimeDir:  filepath.Join(tmp, "run"),
		IsServing:   func() bool { return true },
		WaitAudio:   func() {},
		StartServe:  func() error { t.Fatal("should not start when already serving"); return nil },
		WaitReady:   func() error { return nil },
	})
	if err != nil || !rep2.Skipped {
		t.Fatalf("already-serving restore = (%+v, %v), want skipped", rep2, err)
	}
}
