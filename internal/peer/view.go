package peer

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/ryangerardwilson/tesseract/internal/tmux"
)

// View is one peer as tesseract list peers shows it: where it sits now from
// tmux, and what k2so says about it. tesseract keeps none of k2so's state.
type View struct {
	Address     string `json:"address"`
	Peer        string `json:"peer"`
	Kind        string `json:"kind"`
	Pane        string `json:"pane"`
	Command     string `json:"command"`
	Session     string `json:"session"`
	Agent       string `json:"agent"`
	// Stale is true when the peer's Session started with another harness
	// than the installed k2so; the operator restarts it by hand.
	Stale bool `json:"stale"`
}

// status is one row of k2so harness peer status --json.
type status struct {
	Peer    string `json:"peer"`
	Kind    string `json:"kind"`
	Session string `json:"session"`
	Agent   string `json:"agent"`
	Stale   bool   `json:"stale"`
}

// Peers is every peer of every live managed session, left to right, with
// k2so's Session.
func Peers(api *tmux.API) ([]View, error) {
	rows, err := liveRows(api)
	if err != nil {
		return nil, err
	}
	out, err := k2so(api, "harness", "peer", "status", "--json")
	if err != nil {
		return nil, err
	}
	var statuses []status
	if err := json.Unmarshal([]byte(out), &statuses); err != nil {
		return nil, fmt.Errorf("k2so harness peer status: %w", err)
	}
	byPeer := map[string]status{}
	for _, s := range statuses {
		byPeer[s.Peer] = s
	}
	views := make([]View, 0, len(rows))
	for _, l := range rows {
		s := byPeer[l.Pane.Peer]
		kind := s.Kind
		if kind == "" {
			kind = "unknown"
		}
		views = append(views, View{Address: fmt.Sprintf("%s %d", l.Session, l.Position), Peer: l.Pane.Peer, Kind: kind,
			Pane: l.Pane.ID, Command: l.Pane.Command, Session: s.Session, Agent: s.Agent, Stale: s.Stale})
	}
	return views, nil
}

func listPeers(api *tmux.API, asJSON bool, out io.Writer) error {
	views, err := Peers(api)
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(out).Encode(views)
	}
	for _, v := range views {
		fmt.Fprintln(out, strings.Join(viewFields(v), "\t"))
	}
	return nil
}

// viewFields is a view as columns: address, peer, what runs there, and the
// harness Session.
func viewFields(v View) []string {
	runs := v.Agent
	if runs == "" {
		runs = v.Command
	}
	session := "no session"
	if v.Session != "" {
		session = "session " + v.Session
	}
	fields := []string{v.Address, v.Peer, v.Kind, runs, session}
	if v.Stale {
		fields = append(fields, "stale: restart")
	}
	return fields
}
