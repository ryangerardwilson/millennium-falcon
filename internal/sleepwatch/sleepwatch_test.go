package sleepwatch

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestConsumeTriggersOnPrepareForSleepTrueAndStops(t *testing.T) {
	stream := strings.Join([]string{
		`signal time=1.0 sender=org.freedesktop.DBus -> destination=:1.2 serial=2 path=/org/freedesktop/DBus; interface=org.freedesktop.DBus; member=NameAcquired`,
		`   string ":1.2"`,
		`signal time=2.0 sender=:1.3 -> destination=(null destination) serial=42 path=/org/freedesktop/login1; interface=org.freedesktop.login1.Manager; member=PrepareForSleep`,
		`   boolean false`,
		`signal time=3.0 sender=:1.3 -> destination=(null destination) serial=43 path=/org/freedesktop/login1; interface=org.freedesktop.login1.Manager; member=PrepareForSleep`,
		`   boolean true`,
		`   boolean true`,
	}, "\n") + "\n"

	calls := 0
	err := Consume(strings.NewReader(stream), func() error {
		calls++
		return nil
	})
	if err != nil {
		t.Fatalf("Consume error = %v", err)
	}
	if calls != 1 {
		t.Fatalf("onSleep called %d times, want 1", calls)
	}
}

func TestConsumeReturnsEOFWhenStreamClosesWithoutSleep(t *testing.T) {
	err := Consume(strings.NewReader("boolean false\n"), func() error {
		t.Fatal("onSleep should not run for boolean false")
		return nil
	})
	if !errors.Is(err, io.EOF) {
		t.Fatalf("Consume error = %v, want io.EOF", err)
	}
}

func TestConsumePropagatesCallbackError(t *testing.T) {
	want := errors.New("checkpoint failed")
	err := Consume(strings.NewReader("   boolean true\n"), func() error { return want })
	if !errors.Is(err, want) {
		t.Fatalf("Consume error = %v, want %v", err, want)
	}
}
