package snapshot

import (
	"time"

	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

// AgentActivity is what one quickshell poll saw in a session.
type AgentActivity struct {
	Name     string
	Attached bool
	Total    int
	Working  int
}

// agentState is a saved session's session_agent row, which only this poll
// and restore write. WasWorking is the previous poll's answer, so the poll can see the
// moment work stops. RestoredAt is the restore time until the poll first
// sees the session attached. Zero timestamps are stored as NULL.
type agentState struct {
	WasWorking bool
	SettledAt  int64
	SeenAt     int64
	RestoredAt int64
}

type agentRow struct {
	Name       string `json:"name"`
	WasWorking *int64 `json:"was_working"`
	SettledAt  *int64 `json:"settled_at"`
	SeenAt     *int64 `json:"seen_at"`
	RestoredAt *int64 `json:"restored_at"`
}

func nextAgentState(prev agentState, activity AgentActivity, now int64) agentState {
	next := prev
	working := activity.Total > 0 && activity.Working > 0
	if activity.Total == 0 {
		next.SettledAt = 0
	} else if prev.WasWorking && !working {
		next.SettledAt = now
	}
	next.WasWorking = working
	if activity.Attached {
		next.SeenAt = now
		next.RestoredAt = 0
	}
	// A restored pane comes back detached, and its agent may be idle for a
	// poll, work, and settle again while it starts. Until the operator
	// attaches the session, whatever settles is part of the restore, not
	// unseen work.
	if next.RestoredAt != 0 {
		next.SeenAt = max(next.SeenAt, next.SettledAt)
	}
	return next
}

// restoredAgentState is a restored session's state at the moment restore
// brings it back. The restore is a visit: the operator missed nothing that
// settled before it, the working state saved before shutdown is not work the
// next poll can see stop, and the work its agents do as they come back up is
// seen until the operator attaches the session.
func restoredAgentState(prev agentState, now int64) agentState {
	next := prev
	next.WasWorking = false
	next.SeenAt = max(now, prev.SettledAt)
	next.RestoredAt = now
	return next
}

func agentUnseen(state agentState, activity AgentActivity) bool {
	return state.RestoredAt == 0 && activity.Total > 0 && activity.Working == 0 && state.SettledAt > state.SeenAt
}

// RecordAgentActivity advances the saved agent state of each session that
// has a snapshot row and reports which of them have unseen work. It does
// not publish the database: the next snapshot carries these columns.
func RecordAgentActivity(home string, activity []AgentActivity, now time.Time) (map[string]bool, error) {
	if len(activity) == 0 {
		return nil, nil
	}
	dbPath, err := openDB(home)
	if err != nil {
		return nil, err
	}
	saved, err := readAgentStates(dbPath)
	if err != nil {
		return nil, err
	}
	unseen := map[string]bool{}
	pending := map[string]agentState{}
	for _, current := range activity {
		prev, ok := saved[current.Name]
		if !ok {
			continue
		}
		next := nextAgentState(prev, current, now.Unix())
		unseen[current.Name] = agentUnseen(next, current)
		if next != prev {
			pending[current.Name] = next
		}
	}
	if len(pending) == 0 {
		return unseen, nil
	}
	if err := saveAgentStates(dbPath, pending); err != nil {
		return nil, err
	}
	return unseen, nil
}

// MarkRestoredSeen marks each restored or restarted session as seen at now,
// so startup work while detached is not reported as unseen until the operator
// attaches that session.
func MarkRestoredSeen(home string, sessions []string, now time.Time) error {
	return markRestoredSeen(home, sessions, now)
}

func markRestoredSeen(home string, restored []string, now time.Time) error {
	if len(restored) == 0 {
		return nil
	}
	dbPath, err := openDB(home)
	if err != nil {
		return err
	}
	saved, err := readAgentStates(dbPath)
	if err != nil {
		return err
	}
	pending := map[string]agentState{}
	for _, name := range restored {
		prev, ok := saved[name]
		if !ok {
			continue
		}
		pending[name] = restoredAgentState(prev, now.Unix())
	}
	if len(pending) == 0 {
		return nil
	}
	return saveAgentStates(dbPath, pending)
}

func readAgentStates(dbPath string) (map[string]agentState, error) {
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = orm.Close(db) }()
	var sessions []sessionRow
	if err := db.Limit(500).Find(&sessions).Error; err != nil {
		return nil, err
	}
	var agents []sessionAgentDBRow
	if err := db.Limit(500).Find(&agents).Error; err != nil {
		return nil, err
	}
	byID := make(map[int64]sessionAgentDBRow, len(agents))
	for _, a := range agents {
		byID[a.SessionID] = a
	}
	saved := make(map[string]agentState, len(sessions))
	for _, s := range sessions {
		a := byID[s.ID]
		saved[s.Name] = agentState{
			WasWorking: a.WasWorking != 0,
			SettledAt:  derefInt(a.SettledAt),
			SeenAt:     derefInt(a.SeenAt),
			RestoredAt: derefInt(a.RestoredAt),
		}
	}
	return saved, nil
}

func saveAgentStates(dbPath string, pending map[string]agentState) error {
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	return db.Transaction(func(tx *gorm.DB) error {
		var sessions []sessionRow
		if err := tx.Limit(500).Find(&sessions).Error; err != nil {
			return err
		}
		idByName := make(map[string]int64, len(sessions))
		for _, s := range sessions {
			idByName[s.Name] = s.ID
		}
		for name, st := range pending {
			sid, ok := idByName[name]
			if !ok {
				continue
			}
			wasWorking := int64(0)
			if st.WasWorking {
				wasWorking = 1
			}
			row := sessionAgentDBRow{
				SessionID:  sid,
				WasWorking: wasWorking,
				SettledAt:  intPtrOrNil(st.SettledAt),
				SeenAt:     intPtrOrNil(st.SeenAt),
				RestoredAt: intPtrOrNil(st.RestoredAt),
			}
			if err := tx.Clauses(orm.Upsert(
				[]string{"session_id"},
				[]string{"was_working", "settled_at", "seen_at", "restored_at"},
			)).Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func derefInt(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}
