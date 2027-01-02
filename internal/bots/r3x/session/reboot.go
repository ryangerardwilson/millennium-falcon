package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// RebootSnapshotVersion is the on-disk schema version for musica-resume.json.
const RebootSnapshotVersion = 1

// RebootSnapshot persists Musica's active playback state across reboots.
type RebootSnapshot struct {
	Version        int       `json:"version"`
	CapturedAt     time.Time `json:"captured_at"`
	PendingRestore bool      `json:"pending_restore"`
	Resume         Resume    `json:"resume"`
}

// RestoreOptions configures post-reboot Musica restoration.
type RestoreOptions struct {
	PendingOnly  bool
	Path         string
	RuntimeDir   string
	AudioTimeout time.Duration
	WaitAudio    func()
	StartServe   func() error
	IsServing    func() bool
	WaitReady    func() error
}

// RestoreReport summarizes the result of RestoreFromFile.
type RestoreReport struct {
	Skipped bool   `json:"skipped,omitempty"`
	Path    string `json:"path,omitempty"`
	Offset  string `json:"offset,omitempty"`
	Paused  bool   `json:"paused,omitempty"`
}

// RebootResumePath returns the durable state file path for Musica reboot resume.
// Override with MF_MUSICA_RESUME_FILE or MF_ROOT.
func RebootResumePath() string {
	if override := strings.TrimSpace(os.Getenv("MF_MUSICA_RESUME_FILE")); override != "" {
		return override
	}
	if root := strings.TrimSpace(os.Getenv("MF_ROOT")); root != "" {
		return filepath.Join(root, "state", "musica-resume.json")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".mf", "state", "musica-resume.json")
	}
	return filepath.Join(home, ".mf", "state", "musica-resume.json")
}

// SnapshotLive inspects the running Musica session and returns its active track,
// elapsed offset, paused state, and menu visibility. Returns false when Musica
// is not running or has no track loaded.
func SnapshotLive() (Resume, bool) {
	note := snapshotSession()
	if note.Path == "" {
		return Resume{}, false
	}
	return note, true
}

// SnapshotToFile captures the live Musica session into path. When no track is
// loaded and markPending is true, any stale pending_restore flag is cleared so
// silent reboots stay silent.
func SnapshotToFile(path string, markPending bool, now time.Time) (RebootSnapshot, bool, error) {
	return snapshotToFile(path, markPending, now, SnapshotLive)
}

func snapshotToFile(path string, markPending bool, now time.Time, inspect func() (Resume, bool)) (RebootSnapshot, bool, error) {
	if path == "" {
		path = RebootResumePath()
	}
	note, ok := inspect()
	if !ok {
		if markPending {
			if err := ClearPendingReboot(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return RebootSnapshot{}, false, err
			}
		}
		return RebootSnapshot{}, false, nil
	}
	snap := RebootSnapshot{
		Version:        RebootSnapshotVersion,
		CapturedAt:     now.UTC(),
		PendingRestore: markPending,
		Resume:         note,
	}
	if err := SaveRebootSnapshot(path, snap); err != nil {
		return RebootSnapshot{}, false, err
	}
	return snap, true, nil
}

// SaveRebootSnapshot atomically writes snap to path.
func SaveRebootSnapshot(path string, snap RebootSnapshot) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create musica state dir: %w", err)
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal musica reboot snapshot: %w", err)
	}
	data = append(data, '\n')
	tmp := fmt.Sprintf("%s.tmp.%d", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write temp musica snapshot: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("rename musica snapshot: %w", err)
	}
	return nil
}

// LoadRebootSnapshot reads a persisted RebootSnapshot from path.
func LoadRebootSnapshot(path string) (RebootSnapshot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return RebootSnapshot{}, err
	}
	var snap RebootSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return RebootSnapshot{}, fmt.Errorf("parse musica snapshot: %w", err)
	}
	return snap, nil
}

// ClearPendingReboot marks PendingRestore=false atomically on an existing snapshot.
func ClearPendingReboot(path string) error {
	snap, err := LoadRebootSnapshot(path)
	if err != nil {
		return err
	}
	if !snap.PendingRestore {
		return nil
	}
	snap.PendingRestore = false
	return SaveRebootSnapshot(path, snap)
}

// RestoreFromFile checks the persisted Musica reboot snapshot, atomically clears
// pending_restore before launching, waits briefly for PipeWire audio readiness,
// writes the runtime resume note, and launches mf r3x serve detached so playback
// resumes at the saved track and offset.
func RestoreFromFile(opts RestoreOptions) (RestoreReport, error) {
	path := opts.Path
	if path == "" {
		path = RebootResumePath()
	}
	snap, err := LoadRebootSnapshot(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) && opts.PendingOnly {
			return RestoreReport{Skipped: true}, nil
		}
		return RestoreReport{}, err
	}
	if opts.PendingOnly && !snap.PendingRestore {
		return RestoreReport{Skipped: true}, nil
	}
	if snap.PendingRestore {
		if err := ClearPendingReboot(path); err != nil {
			return RestoreReport{}, fmt.Errorf("clear musica pending_restore: %w", err)
		}
	}
	if snap.Resume.Path == "" {
		return RestoreReport{Skipped: true}, nil
	}
	if info, err := os.Stat(snap.Resume.Path); err != nil || info.IsDir() {
		return RestoreReport{Skipped: true}, nil
	}

	isServing := opts.IsServing
	if isServing == nil {
		isServing = defaultIsServing
	}
	if isServing() {
		return RestoreReport{Skipped: true}, nil
	}

	waitAudio := opts.WaitAudio
	if waitAudio == nil {
		timeout := opts.AudioTimeout
		if timeout <= 0 {
			timeout = 10 * time.Second
		}
		waitAudio = func() { waitAudioSinkReady(timeout) }
	}
	waitAudio()

	if err := WriteResume(opts.RuntimeDir, snap.Resume); err != nil {
		return RestoreReport{}, fmt.Errorf("seed musica runtime resume: %w", err)
	}

	starter := opts.StartServe
	if starter == nil {
		starter = startDetachedServe
	}
	if err := starter(); err != nil {
		return RestoreReport{}, fmt.Errorf("start musica serve: %w", err)
	}

	waitReady := opts.WaitReady
	if waitReady == nil {
		waitReady = waitSocketListening
	}
	_ = waitReady()

	return RestoreReport{
		Path:   snap.Resume.Path,
		Offset: formatClock(snap.Resume.Offset),
		Paused: snap.Resume.Paused,
	}, nil
}

func defaultIsServing() bool {
	path, err := socketPath()
	if err != nil {
		return false
	}
	conn, err := net.DialTimeout("unix", path, 150*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func waitSocketListening() error {
	path, err := socketPath()
	if err != nil {
		return err
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("unix", path, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return errors.New("musica serve did not open control socket")
}

// waitAudioSinkReady waits briefly for PipeWire/PulseAudio to expose a non-null
// default sink so ffplay starts cleanly after graphical login.
func waitAudioSinkReady(timeout time.Duration) {
	if _, err := exec.LookPath("pactl"); err != nil {
		return
	}
	deadline := time.Now().Add(timeout)
	for {
		out, err := exec.Command("pactl", "get-default-sink").Output()
		sink := strings.TrimSpace(string(out))
		if err == nil && sink != "" && sink != "auto_null" && sink != "@DEFAULT_SINK@" {
			return
		}
		if !time.Now().Before(deadline) {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// startDetachedServe launches `mf r3x serve` outside the caller's systemd
// oneshot cgroup via `systemd-run --user --quiet --collect`, falling back to
// setsid if systemd-run is unavailable.
func startDetachedServe() error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	if sr, err := exec.LookPath("systemd-run"); err == nil {
		cmd := exec.Command(sr, "--user", "--quiet", "--collect", "--description=Millennium Falcon Musica playback server", "--", bin, "r3x", "serve")
		if err := cmd.Run(); err == nil {
			return nil
		}
	}
	return startServe()
}

func formatClock(d time.Duration) string {
	if d <= 0 {
		return "00:00"
	}
	total := int(d.Round(time.Second).Seconds())
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}
