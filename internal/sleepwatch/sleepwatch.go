// Package sleepwatch watches logind PrepareForSleep signals on the system
// D-Bus and runs a bounded checkpoint callback right before suspend or
// hibernate so a systemd-inhibit --mode=delay wrapper can release the lock
// once durable local state is written.
package sleepwatch

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

const matchRule = "type='signal',sender='org.freedesktop.login1',interface='org.freedesktop.login1.Manager',member='PrepareForSleep'"

// Consume reads dbus-monitor output line by line and invokes onSleep on the
// first "boolean true" (entering sleep), then returns so the caller can exit
// and release its systemd-inhibit delay lock.
func Consume(r io.Reader, onSleep func() error) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 16*1024), 256*1024)
	for scanner.Scan() {
		if strings.Contains(scanner.Text(), "boolean true") {
			if onSleep == nil {
				return nil
			}
			return onSleep()
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return io.EOF
}

// Run starts dbus-monitor for logind PrepareForSleep signals and runs onSleep
// when the system is about to suspend or hibernate.
func Run(onSleep func() error) error {
	cmd := exec.Command("dbus-monitor", "--system", matchRule)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("dbus-monitor stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start dbus-monitor: %w", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()
	return Consume(stdout, onSleep)
}
