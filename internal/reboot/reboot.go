// Package reboot is tesseract reboot and tesseract shutdown: save the
// sessions, wait for every kept database to reach its copy, then reboot or
// power off. A failed step stops it before that power action.
package reboot

import (
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/appdb"
	"github.com/ryangerardwilson/millennium-falcon/internal/snapshot"
	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

// FlushTimeout is how long nebula keep flush may take. Keep's own 20s default
// is too short for these uploads.
const FlushTimeout = "10m"

// ownDatabases are the sqlite files tesseract keeps under $XDG_RUNTIME_DIR.
// They go to s3 through appdb, not through keep, so the reboot uploads them
// itself and stops when a put fails.
var ownDatabases = []string{"tesseract", "tesseract-peers", "tesseract-desktop", "tesseract-tools"}

// System is everything the reboot touches. Tests replace it.
type System struct {
	// Snapshot saves the session record and returns the databases it uploaded.
	Snapshot func() ([]string, error)
	// Command runs an external command and returns its combined output.
	Command func(name string, args ...string) (string, error)
}

// Local is the live system: the tmux session snapshot, nebula, sync, and
// systemctl.
func Local(api *tmux.API) System {
	return System{
		Snapshot: func() ([]string, error) {
			if _, err := snapshot.WriteRuntimeSnapshotIfNonempty(api, nil); err != nil {
				return nil, err
			}
			return appdb.PublishExisting(ownDatabases...)
		},
		Command: func(name string, args ...string) (string, error) {
			out, err := exec.Command(name, args...).CombinedOutput()
			return string(out), err
		},
	}
}

type keepRow struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// Run saves, then reboots, and returns the exit status. Nothing reboots
// unless every save step succeeded.
func Run(sys System, out, errOut io.Writer) int {
	return finish(sys, out, errOut, "reboot", "reboot", "rebooting")
}

// Shutdown saves, then powers off, and returns the exit status. Nothing
// powers off unless every save step succeeded.
func Shutdown(sys System, out, errOut io.Writer) int {
	return finish(sys, out, errOut, "shutdown", "poweroff", "shutting down")
}

// finish saves, then runs the named systemctl action.
func finish(sys System, out, errOut io.Writer, command, action, gerund string) int {
	uploaded, kept, code := save(sys, errOut, command, gerund)
	if code != 0 {
		return code
	}
	fmt.Fprintf(out, "tesseract %s: saved session snapshot, uploaded %s, kept %s\n", command, list(uploaded), list(kept))
	if text, err := sys.Command("sync"); err != nil {
		return refuse(errOut, command, gerund, "sync: %s", reason(text, err))
	}
	if text, err := sys.Command("systemctl", action); err != nil {
		fmt.Fprintf(errOut, "tesseract %s: systemctl %s refused: %s; the save above stands\n", command, action, reason(text, err))
		return 1
	}
	return 0
}

// save snapshots, uploads, and waits for keep. A failed step prints and
// returns a non-zero code.
func save(sys System, errOut io.Writer, command, gerund string) ([]string, []string, int) {
	uploaded, err := sys.Snapshot()
	if err != nil {
		return nil, nil, refuse(errOut, command, gerund, "session snapshot: %v", err)
	}
	if text, err := sys.Command("nebula", "keep", "sweep"); err != nil {
		return nil, nil, refuse(errOut, command, gerund, "nebula keep sweep: %s", reason(text, err))
	}
	flushText, flushErr := sys.Command("nebula", "keep", "flush", "--timeout", FlushTimeout)
	kept, lagging, err := keepStatus(sys)
	if err != nil {
		return nil, nil, refuse(errOut, command, gerund, "nebula keep status: %v", err)
	}
	if len(lagging) > 0 {
		return nil, nil, refuse(errOut, command, gerund, "still unkept after %s: %s", FlushTimeout, strings.Join(lagging, ", "))
	}
	if flushErr != nil {
		return nil, nil, refuse(errOut, command, gerund, "nebula keep flush: %s", reason(flushText, flushErr))
	}
	return uploaded, kept, 0
}

// keepStatus reads nebula keep status and splits the names into kept and
// lagging.
func keepStatus(sys System) (kept, lagging []string, err error) {
	text, err := sys.Command("nebula", "keep", "status", "--json")
	if err != nil {
		return nil, nil, fmt.Errorf("%s", reason(text, err))
	}
	var rows []keepRow
	if err := json.Unmarshal([]byte(text), &rows); err != nil {
		return nil, nil, fmt.Errorf("unreadable output: %w", err)
	}
	for _, row := range rows {
		if row.State == "ok" {
			kept = append(kept, row.Name)
		} else {
			lagging = append(lagging, row.Name)
		}
	}
	return kept, lagging, nil
}

func refuse(errOut io.Writer, command, gerund, format string, args ...any) int {
	fmt.Fprintf(errOut, "tesseract %s: %s; not %s\n", command, fmt.Sprintf(format, args...), gerund)
	return 1
}

func reason(text string, err error) string {
	if text = strings.TrimSpace(text); text != "" {
		return text
	}
	return err.Error()
}

func list(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
