package browser

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

func TestDeleteRequiresConfirmation(t *testing.T) {
	m := model{
		mode:     "select",
		sessions: []tmux.Session{{Name: "alpha"}},
	}

	next, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	got := next.(model)
	if cmd != nil {
		t.Fatalf("first press of d must not execute delete immediately")
	}
	if got.confirmDelete != "alpha" || !strings.Contains(got.status, "Press d again to delete alpha") {
		t.Fatalf("unexpected confirmation state: confirm=%q status=%q", got.confirmDelete, got.status)
	}

	// Navigating clears confirmation.
	cleared, _ := got.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if cleared.(model).confirmDelete != "" {
		t.Fatalf("expected non-d key to clear pending delete confirmation")
	}

	// Expired confirmation re-arms instead of deleting.
	got.confirmUntil = time.Now().Add(-time.Second)
	rearmed, cmd := got.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if cmd != nil || rearmed.(model).confirmDelete != "alpha" {
		t.Fatalf("expired confirmation should re-arm, got confirm=%q cmd=%v", rearmed.(model).confirmDelete, cmd)
	}
}
