package oncejob

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/parser"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/paths"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/sqlxdb"
)

const importedNowClaimsKey = "imported_now_claims"

const claimColumns = "claim_key, job_id, load_id, loaded_at, line, schedule, cwd, prompt, claimed_at"

// dbMu keeps import and claim writes ordered in this process. Import inserts
// are one transaction and no-op once meta key imported_now_claims exists,
// including when another process imported first.
var dbMu sync.Mutex

type Store struct {
	paths paths.Paths
	path  string
}

type State struct {
	Jobs map[string]Claim `json:"jobs"`
}

type Claim struct {
	JobID     string    `json:"job_id"`
	LoadID    string    `json:"load_id,omitempty"`
	LoadedAt  time.Time `json:"loaded_at,omitempty"`
	Line      int       `json:"line"`
	Schedule  string    `json:"schedule"`
	CWD       string    `json:"cwd"`
	Prompt    string    `json:"prompt"`
	ClaimedAt time.Time `json:"claimed_at"`
}

func NewStore(p paths.Paths) Store {
	return Store{
		paths: p,
		path:  filepath.Join(p.StateDir, "now-runs.json"),
	}
}

// Open imports now-runs.json the first time this database is used.
func (s Store) Open() error {
	if err := paths.EnsureState(s.paths); err != nil {
		return err
	}
	return s.withDB(func(string) error { return nil })
}

func (s Store) Claim(job parser.Job, loadedAt time.Time) (bool, error) {
	if err := paths.EnsureState(s.paths); err != nil {
		return false, err
	}
	claimed := false
	err := s.withDB(func(dbPath string) error {
		loadID := LoadID(loadedAt)
		key := claimKey(job.ID, loadID)
		if _, ok, err := claimTime(dbPath, key); err != nil {
			return err
		} else if ok {
			return nil
		}

		legacyAt, legacy, err := claimTime(dbPath, job.ID)
		if err != nil {
			return err
		}
		fresh := claimFor(job, loadID, loadedAt)
		var script strings.Builder
		script.WriteString("BEGIN IMMEDIATE;\n")
		if legacy {
			script.WriteString("DELETE FROM now_claim WHERE claim_key = " + sqlxdb.Quote(job.ID) + ";\n")
			if legacyAt.IsZero() || !loadedAt.After(legacyAt) {
				script.WriteString(claimInsert(key, fresh, false))
				script.WriteString("COMMIT;\n")
				return sqlxdb.Exec(dbPath, script.String())
			}
		}
		script.WriteString(claimInsert(key, fresh, false))
		script.WriteString("COMMIT;\n")
		if err := sqlxdb.Exec(dbPath, script.String()); err != nil {
			return err
		}
		claimed = true
		return nil
	})
	return claimed, err
}

func LoadID(loadedAt time.Time) string {
	if loadedAt.IsZero() {
		loadedAt = time.Now()
	}
	return strconv.FormatInt(loadedAt.UTC().UnixNano(), 10)
}

func claimKey(jobID string, loadID string) string {
	return jobID + "@" + loadID
}

func claimFor(job parser.Job, loadID string, loadedAt time.Time) Claim {
	return Claim{
		JobID:     job.ID,
		LoadID:    loadID,
		LoadedAt:  loadedAt,
		Line:      job.Line,
		Schedule:  job.Schedule,
		CWD:       job.CWD,
		Prompt:    job.Prompt,
		ClaimedAt: time.Now(),
	}
}

func (s Store) withDB(fn func(dbPath string) error) error {
	dbMu.Lock()
	defer dbMu.Unlock()
	dbPath, err := sqlxdb.Open(s.paths)
	if err != nil {
		return err
	}
	if err := importClaims(s.path, dbPath); err != nil {
		return err
	}
	return fn(dbPath)
}

func importClaims(path, dbPath string) error {
	_, ok, err := sqlxdb.Meta(dbPath, importedNowClaimsKey)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return sqlxdb.EnsureMeta(dbPath, importedNowClaimsKey, "1")
		}
		return err
	}
	var state State
	if err := json.Unmarshal(content, &state); err != nil {
		return err
	}
	keys := make([]string, 0, len(state.Jobs))
	for key := range state.Jobs {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var script strings.Builder
	script.WriteString("BEGIN IMMEDIATE;\n")
	for _, key := range keys {
		script.WriteString(claimInsert(key, state.Jobs[key], true))
	}
	script.WriteString(sqlxdb.EnsureMetaSQL(importedNowClaimsKey, "1"))
	script.WriteString("COMMIT;\n")
	return sqlxdb.Exec(dbPath, script.String())
}

func claimTime(dbPath, key string) (time.Time, bool, error) {
	var rows []struct {
		ClaimedAt string `json:"claimed_at"`
	}
	if err := sqlxdb.QueryJSON(dbPath, "SELECT claimed_at FROM now_claim WHERE claim_key = "+sqlxdb.Quote(key)+" LIMIT 1", &rows); err != nil {
		return time.Time{}, false, err
	}
	if len(rows) == 0 {
		return time.Time{}, false, nil
	}
	parsed, err := sqlxdb.ParseTime(rows[0].ClaimedAt)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("claim %s: %w", key, err)
	}
	return parsed, true, nil
}

func claimInsert(key string, claim Claim, guard bool) string {
	values := strings.Join([]string{
		sqlxdb.Quote(key),
		sqlxdb.Quote(claim.JobID),
		sqlxdb.OptionalText(claim.LoadID),
		sqlxdb.OptionalTime(claim.LoadedAt),
		strconv.Itoa(claim.Line),
		sqlxdb.Quote(claim.Schedule),
		sqlxdb.OptionalText(claim.CWD),
		sqlxdb.OptionalText(claim.Prompt),
		sqlxdb.Time(claim.ClaimedAt),
	}, ", ")
	if guard {
		return "INSERT INTO now_claim (" + claimColumns + ") SELECT " + values + " WHERE NOT EXISTS (SELECT 1 FROM meta WHERE key = " + sqlxdb.Quote(importedNowClaimsKey) + ");\n"
	}
	return "INSERT INTO now_claim (" + claimColumns + ") VALUES (" + values + ");\n"
}
