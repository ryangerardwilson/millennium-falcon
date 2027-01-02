package reboot

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

// EmergencyKeepTimeout bounds nebula keep flush during a critical-battery
// shutdown so an offline host or lagging database never delays poweroff until
// sudden power loss.
const EmergencyKeepTimeout = "15s"

// EmergencySystem abstracts the side effects of a critical-battery shutdown.
type EmergencySystem struct {
	Notify        func(urgency, heading, body string)
	Checkpoint    func(errOut io.Writer) error
	Command       func(name string, args ...string) (string, error)
	StillCritical func() bool
}

// LocalEmergency returns an EmergencySystem wired to the local host.
func LocalEmergency(api *tmux.API, stillCritical func() bool) EmergencySystem {
	return EmergencySystem{
		Notify: func(urgency, heading, body string) {
			bin, err := os.Executable()
			if err != nil || bin == "" {
				bin = "mf"
			}
			_ = exec.Command(bin, "r2d2", "notify", "--urgency", urgency, "heading", heading, "body", body).Run()
		},
		Checkpoint: func(errOut io.Writer) error {
			return Checkpoint(api, errOut)
		},
		Command: func(name string, args ...string) (string, error) {
			out, err := exec.Command(name, args...).CombinedOutput()
			return string(out), err
		},
		StillCritical: stillCritical,
	}
}

// EmergencyShutdown runs a bounded, best-effort save and cleanly powers off
// the machine when battery is critical. Unlike interactive Shutdown, offline
// or lagging nebula uploads are logged and never block poweroff. If
// StillCritical returns false after saving (for example, the charger was
// connected), poweroff is cancelled and poweredOff is false.
func EmergencyShutdown(sys EmergencySystem, capacity int, out, errOut io.Writer) (poweredOff bool, err error) {
	if sys.Notify != nil {
		sys.Notify("critical", "Critical Battery", fmt.Sprintf("Battery at %d%% — saving state and shutting down", capacity))
	}
	if sys.Checkpoint != nil {
		if cpErr := sys.Checkpoint(errOut); cpErr != nil && errOut != nil {
			fmt.Fprintf(errOut, "mf watch battery: checkpoint: %v\n", cpErr)
		}
	}
	if sys.Command != nil {
		if text, sweepErr := sys.Command("nebula", "keep", "sweep"); sweepErr != nil && errOut != nil {
			fmt.Fprintf(errOut, "mf watch battery: nebula keep sweep: %s\n", reason(text, sweepErr))
		}
		if text, flushErr := sys.Command("nebula", "keep", "flush", "--timeout", EmergencyKeepTimeout); flushErr != nil && errOut != nil {
			fmt.Fprintf(errOut, "mf watch battery: nebula keep flush: %s\n", reason(text, flushErr))
		}
		if text, syncErr := sys.Command("sync"); syncErr != nil && errOut != nil {
			fmt.Fprintf(errOut, "mf watch battery: sync: %s\n", reason(text, syncErr))
		}
	}
	if sys.StillCritical != nil && !sys.StillCritical() {
		if sys.Notify != nil {
			sys.Notify("normal", "Critical Battery", "Shutdown cancelled — charger connected")
		}
		if out != nil {
			fmt.Fprintln(out, "mf watch battery: shutdown cancelled (charger connected or battery recovered)")
		}
		return false, nil
	}
	if out != nil {
		fmt.Fprintf(out, "mf watch battery: battery at %d%%, powering off\n", capacity)
	}
	if sys.Command == nil {
		return true, nil
	}
	if text, poErr := sys.Command("systemctl", "poweroff"); poErr != nil {
		return false, fmt.Errorf("systemctl poweroff: %s", reason(text, poErr))
	}
	return true, nil
}
