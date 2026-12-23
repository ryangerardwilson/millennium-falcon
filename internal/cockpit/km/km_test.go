package km

import (
	"bytes"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

func TestKMHelpPrintsUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"help"}, &out, &errb); code != 0 {
		t.Fatalf("code = %d, err = %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "mf cockpit km") {
		t.Fatalf("unexpected help: %s", out.String())
	}
}

func TestTogglePersistsKMEnabledInShipYAML(t *testing.T) {
	home := t.TempDir()
	layout := paths.Resolve(home)
	m := model{layout: layout, cfg: coreconfig.DefaultShipConfig()}
	if !m.cfg.KM.Enabled {
		t.Fatal("default km should be enabled")
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	updated := next.(model)
	if updated.cfg.KM.Enabled {
		t.Fatal("t did not toggle km.enabled off")
	}
	loaded, err := coreconfig.LoadShip(layout)
	if err != nil {
		t.Fatalf("LoadShip: %v", err)
	}
	if loaded.KM.Enabled {
		t.Fatal("ship.yaml did not persist km.enabled = false")
	}
}
