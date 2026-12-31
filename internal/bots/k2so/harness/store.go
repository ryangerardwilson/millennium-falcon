package harness

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/sqlxdb"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/version"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

// CheckResult enumerates allowed guard check outcomes (TY-7).
type CheckResult string

const (
	CheckAllowed CheckResult = "allowed"
	CheckRefused CheckResult = "refused"
	CheckPassed  CheckResult = "passed"
	CheckFailed  CheckResult = "failed"
)

// GuardKind enumerates allowed harness guard categories (TY-7).
type GuardKind string

const (
	GuardRefuse  GuardKind = "refuse"
	GuardReverse GuardKind = "reverse"
	GuardVerify  GuardKind = "verify"
)

// Check is one guard's result on a Step.
type Check struct {
	Name     string `json:"name"`
	Result   string `json:"result"` // allowed, refused, passed, or failed
	Detail   string `json:"detail"`
	Reversal string `json:"reversal_ref"`
}

// Guard is a rule the broker applies. It is recorded only with the evidence
// that it is needed and the condition that would remove it.
type Guard struct {
	Name             string
	Kind             string // refuse, reverse, or verify
	FailureClass     string
	Evidence         string
	RemovalCondition string
}

type harnessTaskRow struct {
	ID          string  `gorm:"column:id;primaryKey"`
	Repo        string  `gorm:"column:repo;not null"`
	RequestedAt int64   `gorm:"column:requested_at;not null"`
	EndedAt     *int64  `gorm:"column:ended_at"`
	Status      string  `gorm:"column:status;not null"`
	RequestedBy *string `gorm:"column:requested_by"`
	BaseBranch  *string `gorm:"column:base_branch"`
}

func (harnessTaskRow) TableName() string { return "harness_task" }

type harnessSessionRow struct {
	ID             string  `gorm:"column:id;primaryKey"`
	TaskID         string  `gorm:"column:task_id;not null"`
	Agent          string  `gorm:"column:agent;not null"`
	ParentID       *string `gorm:"column:parent_id"`
	Repo           string  `gorm:"column:repo;not null"`
	Worktree       string  `gorm:"column:worktree;not null"`
	Branch         string  `gorm:"column:branch;not null"`
	Base           string  `gorm:"column:base;not null"`
	ScratchDir     string  `gorm:"column:scratch_dir;not null"`
	BuildDir       string  `gorm:"column:build_dir;not null"`
	TmuxPane       string  `gorm:"column:tmux_pane;not null"`
	StartedAt      int64   `gorm:"column:started_at;not null"`
	EndedAt        *int64  `gorm:"column:ended_at"`
	PeerID         *string `gorm:"column:peer_id"`
	HarnessVersion string  `gorm:"column:harness_version;not null"`
}

func (harnessSessionRow) TableName() string { return "harness_session" }

type harnessStepRow struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	SessionID   string `gorm:"column:session_id;not null"`
	Action      string `gorm:"column:action;not null"`
	AttemptedAt int64  `gorm:"column:attempted_at;not null"`
	Outcome     string `gorm:"column:outcome;not null"`
	Detail      string `gorm:"column:detail;not null"`
}

func (harnessStepRow) TableName() string { return "harness_step" }

type harnessCheckRow struct {
	ID          int64   `gorm:"column:id;primaryKey;autoIncrement"`
	SessionID   string  `gorm:"column:session_id;not null"`
	StepID      int64   `gorm:"column:step_id;not null"`
	Name        string  `gorm:"column:name;not null"`
	Result      string  `gorm:"column:result;not null"`
	Detail      string  `gorm:"column:detail;not null"`
	ReversalRef *string `gorm:"column:reversal_ref"`
}

func (harnessCheckRow) TableName() string { return "harness_check" }

type harnessGuardRow struct {
	Name             string `gorm:"column:name;primaryKey"`
	Kind             string `gorm:"column:kind;not null"`
	FailureClass     string `gorm:"column:failure_class;not null"`
	Evidence         string `gorm:"column:evidence;not null"`
	RemovalCondition string `gorm:"column:removal_condition;not null"`
}

func (harnessGuardRow) TableName() string { return "harness_guard" }

type harnessFileRow struct {
	SessionID string `gorm:"column:session_id;primaryKey"`
	Path      string `gorm:"column:path;primaryKey"`
	Hash      string `gorm:"column:hash;not null"`
}

func (harnessFileRow) TableName() string { return "harness_file" }

type harnessLeaseRow struct {
	ID         int64  `gorm:"column:id;primaryKey"`
	SessionID  string `gorm:"column:session_id;not null"`
	ReleasedAt *int64 `gorm:"column:released_at"`
}

func (harnessLeaseRow) TableName() string { return "harness_lease" }

var now = func() int64 { return time.Now().Unix() }

func q(s string) string { return sqlxdb.Quote(s) }

func qOrNull(s string) string {
	if s == "" {
		return "NULL"
	}
	return q(s)
}

func strOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// recordStep writes a Step and its Checks in one ORM transaction (DA-2, DA-3, DA-10).
func recordStep(session, action, outcome, detail string, checks []Check) error {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	if err := db.Transaction(func(tx *gorm.DB) error {
		step := harnessStepRow{
			SessionID:   session,
			Action:      action,
			AttemptedAt: now(),
			Outcome:     outcome,
			Detail:      detail,
		}
		if err := tx.Create(&step).Error; err != nil {
			return err
		}
		for _, c := range checks {
			rec := harnessCheckRow{
				SessionID:   session,
				StepID:      step.ID,
				Name:        c.Name,
				Result:      c.Result,
				Detail:      c.Detail,
				ReversalRef: strOrNil(c.Reversal),
			}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

// stepSQL is retained for callers composing a single transaction with legacy sqlxdb.Exec.
func stepSQL(session, action, outcome, detail string, checks []Check) string {
	var b strings.Builder
	fmt.Fprintf(&b, "INSERT INTO harness_step(session_id, action, attempted_at, outcome, detail) VALUES (%s, %s, %d, %s, %s);\n",
		q(session), q(action), now(), q(outcome), q(detail))
	for _, c := range checks {
		ref := "NULL"
		if c.Reversal != "" {
			ref = q(c.Reversal)
		}
		fmt.Fprintf(&b, "INSERT INTO harness_check(session_id, step_id, name, result, detail, reversal_ref) "+
			"VALUES (%s, (SELECT MAX(id) FROM harness_step WHERE session_id = %s), %s, %s, %s, %s);\n",
			q(session), q(session), q(c.Name), q(c.Result), q(c.Detail), ref)
	}
	return b.String()
}

func refuseStep(session, action, detail, guard, why string) error {
	return recordStep(session, action, string(CheckRefused), detail, []Check{{Name: guard, Result: string(CheckRefused), Detail: why}})
}

// RecordGuard records a Guard through internal/core/orm.
func RecordGuard(g Guard) error {
	if strings.TrimSpace(g.Evidence) == "" || strings.TrimSpace(g.RemovalCondition) == "" {
		return fmt.Errorf("guard %q: a guard needs evidence and a removal condition", g.Name)
	}
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	rec := harnessGuardRow{
		Name:             g.Name,
		Kind:             g.Kind,
		FailureClass:     g.FailureClass,
		Evidence:         g.Evidence,
		RemovalCondition: g.RemovalCondition,
	}
	if err := db.Create(&rec).Error; err != nil {
		return err
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

// openSessionTx atomically writes harness_task (when root), harness_session,
// and the initial session hook file hashes in one SQLite transaction (SO-6).
func openSessionTx(s *Session) error {
	hashes := map[string]string{}
	for _, rel := range sessionHookFiles {
		hashes[rel] = fileHash(filepath.Join(s.Worktree, filepath.FromSlash(rel)))
	}
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	if err := db.Transaction(func(tx *gorm.DB) error {
		t := now()
		if s.ParentID == "" {
			task := harnessTaskRow{
				ID:          s.TaskID,
				Repo:        s.Repo,
				RequestedAt: t,
				Status:      "running",
				RequestedBy: strOrNil(s.RequestedBy),
				BaseBranch:  strOrNil(s.BaseBranch),
			}
			if err := tx.Create(&task).Error; err != nil {
				return err
			}
		}
		sess := harnessSessionRow{
			ID:             s.ID,
			TaskID:         s.TaskID,
			Agent:          s.Agent,
			ParentID:       strOrNil(s.ParentID),
			Repo:           s.Repo,
			Worktree:       s.Worktree,
			Branch:         s.Branch,
			Base:           s.Base,
			ScratchDir:     s.Scratch,
			BuildDir:       s.Build,
			TmuxPane:       s.Pane,
			StartedAt:      t,
			PeerID:         strOrNil(s.PeerID),
			HarnessVersion: version.String(),
		}
		if err := tx.Create(&sess).Error; err != nil {
			return err
		}
		for path, hash := range hashes {
			rec := harnessFileRow{SessionID: s.ID, Path: path, Hash: hash}
			if err := tx.Clauses(orm.Upsert([]string{"session_id", "path"}, []string{"hash"})).Create(&rec).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

func insertTask(id, repo, requestedBy, baseBranch string) error {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	rec := harnessTaskRow{
		ID:          id,
		Repo:        repo,
		RequestedAt: now(),
		Status:      "running",
		RequestedBy: strOrNil(requestedBy),
		BaseBranch:  strOrNil(baseBranch),
	}
	if err := db.Create(&rec).Error; err != nil {
		return err
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

func insertSession(s *Session) error {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	rec := harnessSessionRow{
		ID:             s.ID,
		TaskID:         s.TaskID,
		Agent:          s.Agent,
		ParentID:       strOrNil(s.ParentID),
		Repo:           s.Repo,
		Worktree:       s.Worktree,
		Branch:         s.Branch,
		Base:           s.Base,
		ScratchDir:     s.Scratch,
		BuildDir:       s.Build,
		TmuxPane:       s.Pane,
		StartedAt:      now(),
		PeerID:         strOrNil(s.PeerID),
		HarnessVersion: version.String(),
	}
	if err := db.Create(&rec).Error; err != nil {
		return err
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

// reopenSession atomically reopens the existing Session owning s.Worktree (DA-10).
func reopenSession(s *Session) (bool, error) {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return false, err
	}
	defer func() { _ = orm.Close(db) }()
	var found bool
	if err := db.Transaction(func(tx *gorm.DB) error {
		var row harnessSessionRow
		err := tx.Clauses(orm.Eq("worktree", s.Worktree)).First(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		s.ID, s.TaskID = row.ID, row.TaskID
		t := now()
		if err := tx.Model(&harnessSessionRow{}).
			Clauses(orm.Eq("id", s.ID)).
			Updates(map[string]any{
				"ended_at":        nil,
				"started_at":      t,
				"tmux_pane":       s.Pane,
				"agent":           s.Agent,
				"branch":          s.Branch,
				"base":            s.Base,
				"peer_id":         strOrNil(s.PeerID),
				"harness_version": version.String(),
			}).Error; err != nil {
			return err
		}
		return tx.Model(&harnessTaskRow{}).
			Clauses(orm.Eq("id", s.TaskID)).
			Updates(map[string]any{
				"ended_at": nil,
				"status":   "running",
			}).Error
	}); err != nil {
		return false, err
	}
	if found {
		_ = sqlxdb.MarkChanged()
	}
	return found, nil
}

// endSession atomically closes a Session, releases its Leases, and ends its Task.
func endSession(s *Session) error {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	if err := db.Transaction(func(tx *gorm.DB) error {
		t := now()
		if err := tx.Model(&harnessSessionRow{}).
			Clauses(orm.Eq("id", s.ID)).
			Update("ended_at", t).Error; err != nil {
			return err
		}
		if err := tx.Model(&harnessLeaseRow{}).
			Clauses(orm.Eq("session_id", s.ID), clause.Eq{Column: clause.Column{Name: "released_at"}, Value: nil}).
			Update("released_at", t).Error; err != nil {
			return err
		}
		if s.ParentID == "" {
			if err := tx.Model(&harnessTaskRow{}).
				Clauses(orm.Eq("id", s.TaskID)).
				Updates(map[string]any{"ended_at": t, "status": "ended"}).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

func recordFiles(session string, hashes map[string]string) error {
	if len(hashes) == 0 {
		return nil
	}
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	if err := db.Transaction(func(tx *gorm.DB) error {
		for path, hash := range hashes {
			rec := harnessFileRow{SessionID: session, Path: path, Hash: hash}
			if err := tx.Clauses(orm.Upsert([]string{"session_id", "path"}, []string{"hash"})).Create(&rec).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

func recordedFiles(session string) (map[string]string, error) {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return nil, err
	}
	defer func() { _ = orm.Close(db) }()
	var rows []harnessFileRow
	if err := db.Clauses(orm.Eq("session_id", session)).Limit(5000).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		out[r.Path] = r.Hash
	}
	return out, nil
}

func countWhere(table, where string) (int, error) {
	var rows []struct {
		N int `json:"n"`
	}
	if err := sqlxdb.Query("SELECT COUNT(*) AS n FROM "+table+" WHERE "+where, &rows); err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0].N, nil
}

func stepChecks(session, action string) ([]Check, error) {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return nil, err
	}
	defer func() { _ = orm.Close(db) }()
	var steps []harnessStepRow
	if err := db.Clauses(orm.Eq("session_id", session), orm.Eq("action", action)).Limit(5000).Find(&steps).Error; err != nil {
		return nil, err
	}
	if len(steps) == 0 {
		return nil, nil
	}
	stepIDs := make([]any, 0, len(steps))
	for _, st := range steps {
		stepIDs = append(stepIDs, st.ID)
	}
	var checks []harnessCheckRow
	if err := db.Clauses(orm.IN("step_id", stepIDs...), orm.OrderAsc("id")).Limit(5000).Find(&checks).Error; err != nil {
		return nil, err
	}
	out := make([]Check, 0, len(checks))
	for _, c := range checks {
		rev := ""
		if c.ReversalRef != nil {
			rev = *c.ReversalRef
		}
		out = append(out, Check{Name: c.Name, Result: c.Result, Detail: c.Detail, Reversal: rev})
	}
	return out, nil
}

func itoa(n int) string { return strconv.Itoa(n) }
