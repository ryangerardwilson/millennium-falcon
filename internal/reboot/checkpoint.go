package reboot

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/ryangerardwilson/millennium-falcon/internal/appdb"
	"github.com/ryangerardwilson/millennium-falcon/internal/snapshot"
	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

// SleepS3Timeout bounds each S3 put during a pre-sleep checkpoint so the sleep
// delay inhibitor is always released well inside logind's InhibitDelayMaxSec.
const SleepS3Timeout = "4s"

// MirrorOwn mirrors any existing tesseract runtime databases to ~/.tesseract/state/.
func MirrorOwn() []string {
	return appdb.MirrorExisting(ownDatabases...)
}

// Checkpoint saves live tmux sessions, mirrors every existing tesseract runtime
// database to ~/.tesseract/state/, attempts a bounded-timeout S3 upload, and
// flushes filesystem buffers. S3 failures are logged as warnings and do not
// fail the checkpoint so pre-sleep inhibitors release promptly even offline.
func Checkpoint(api *tmux.API, errOut io.Writer) error {
	restoreTimeout := withDefaultS3Timeout(SleepS3Timeout)
	defer restoreTimeout()

	if _, err := snapshot.WriteRuntimeSnapshotIfNonempty(api, nil); err != nil {
		if errOut != nil {
			fmt.Fprintf(errOut, "tesseract checkpoint: snapshot: %v\n", err)
		}
	}
	appdb.MirrorExisting(ownDatabases...)
	_ = exec.Command("sync").Run()
	return nil
}

func withDefaultS3Timeout(value string) func() {
	prev, had := os.LookupEnv("TESSERACT_S3_TIMEOUT")
	if had && prev != "" {
		return func() {}
	}
	_ = os.Setenv("TESSERACT_S3_TIMEOUT", value)
	return func() {
		if had {
			_ = os.Setenv("TESSERACT_S3_TIMEOUT", prev)
		} else {
			_ = os.Unsetenv("TESSERACT_S3_TIMEOUT")
		}
	}
}
