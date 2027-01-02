package reboot

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestEmergencyShutdownSavesFlushesSyncsAndPowersOffEvenWhenNebulaOffline(t *testing.T) {
	var calls []string
	var notifications []string
	sys := EmergencySystem{
		Notify: func(urgency, heading, body string) {
			notifications = append(notifications, urgency+"|"+heading+"|"+body)
		},
		Checkpoint: func(io.Writer) error {
			calls = append(calls, "checkpoint")
			return nil
		},
		Command: func(name string, args ...string) (string, error) {
			cmd := strings.TrimSpace(name + " " + strings.Join(args, " "))
			calls = append(calls, cmd)
			if name == "nebula" {
				return "offline", errors.New("exit status 1")
			}
			return "", nil
		},
		StillCritical: func() bool {
			calls = append(calls, "recheck")
			return true
		},
	}

	var out, errOut bytes.Buffer
	poweredOff, err := EmergencyShutdown(sys, 5, &out, &errOut)
	if err != nil {
		t.Fatalf("EmergencyShutdown error = %v", err)
	}
	if !poweredOff {
		t.Fatal("poweredOff = false, want true")
	}
	wantCalls := []string{
		"checkpoint",
		"nebula keep sweep",
		"nebula keep flush --timeout 15s",
		"sync",
		"recheck",
		"systemctl poweroff",
	}
	if strings.Join(calls, "\n") != strings.Join(wantCalls, "\n") {
		t.Fatalf("calls =\n%s\nwant:\n%s", strings.Join(calls, "\n"), strings.Join(wantCalls, "\n"))
	}
	if len(notifications) != 1 || !strings.Contains(notifications[0], "critical|Critical Battery|Battery at 5%") {
		t.Fatalf("notifications = %v", notifications)
	}
	if !strings.Contains(errOut.String(), "nebula keep sweep: offline") {
		t.Fatalf("expected offline warning in stderr, got %q", errOut.String())
	}
}

func TestEmergencyShutdownCancelsWhenChargerConnectedDuringSave(t *testing.T) {
	var calls []string
	var notifications []string
	sys := EmergencySystem{
		Notify: func(urgency, heading, body string) {
			notifications = append(notifications, urgency+"|"+heading+"|"+body)
		},
		Checkpoint: func(io.Writer) error {
			calls = append(calls, "checkpoint")
			return nil
		},
		Command: func(name string, args ...string) (string, error) {
			cmd := strings.TrimSpace(name + " " + strings.Join(args, " "))
			calls = append(calls, cmd)
			return "", nil
		},
		StillCritical: func() bool { return false },
	}

	var out, errOut bytes.Buffer
	poweredOff, err := EmergencyShutdown(sys, 4, &out, &errOut)
	if err != nil {
		t.Fatalf("EmergencyShutdown error = %v", err)
	}
	if poweredOff {
		t.Fatal("poweredOff = true, want false when charger connected")
	}
	for _, c := range calls {
		if strings.Contains(c, "poweroff") {
			t.Fatalf("unexpected poweroff call: %v", calls)
		}
	}
	if len(notifications) != 2 || !strings.Contains(notifications[1], "cancelled") {
		t.Fatalf("notifications = %v", notifications)
	}
}
