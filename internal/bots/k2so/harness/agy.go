package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// agyStateDir is the Antigravity CLI state directory under home.
func agyStateDir(home string) string {
	return filepath.Join(home, ".gemini", "antigravity-cli")
}

type agySummaryRow struct {
	ID            string `json:"conversation_id"`
	WorkspaceURIs string `json:"workspace_uris"`
}

// newestAgy finds the newest top-level Antigravity conversation recorded in
// ~/.gemini/antigravity-cli/conversation_summaries.db whose workspace_uris
// includes a path inside worktree, and returns its id and transcript path.
func newestAgy(home, worktree string) (string, string, error) {
	root := agyStateDir(home)
	db := filepath.Join(root, "conversation_summaries.db")
	if _, err := os.Stat(db); err != nil {
		return "", "", fmt.Errorf("agy keeps no conversation for %s", worktree)
	}
	rows, err := queryAgySummaries(db)
	if err != nil {
		return "", "", err
	}
	for _, row := range rows {
		if row.ID == "" || !agyMatchesWorktree(row.WorkspaceURIs, worktree) {
			continue
		}
		if transcript := agyTranscriptPath(root, row.ID); transcript != "" {
			return row.ID, transcript, nil
		}
	}
	return "", "", fmt.Errorf("agy keeps no conversation for %s", worktree)
}

func queryAgySummaries(dbPath string) ([]agySummaryRow, error) {
	query := "SELECT conversation_id, workspace_uris FROM conversation_summaries WHERE parent_conversation_id = '' ORDER BY last_modified_time DESC;"
	cmd := exec.Command("sqlite3", "-readonly", "-json", dbPath, query)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("read agy conversations: %s", msg)
	}
	raw := bytes.TrimSpace(stdout.Bytes())
	if len(raw) == 0 {
		return nil, nil
	}
	var rows []agySummaryRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("decode agy conversations: %w", err)
	}
	return rows, nil
}

func agyMatchesWorktree(rawURIs, worktree string) bool {
	var uris []string
	if err := json.Unmarshal([]byte(rawURIs), &uris); err != nil {
		return false
	}
	for _, raw := range uris {
		p := fileURIPath(raw)
		if p != "" && within(worktree, p) {
			return true
		}
	}
	return false
}

func fileURIPath(raw string) string {
	if !strings.HasPrefix(raw, "file://") {
		if filepath.IsAbs(raw) {
			return filepath.Clean(raw)
		}
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Path == "" {
		return ""
	}
	return filepath.Clean(u.Path)
}

func agyTranscriptPath(root, id string) string {
	logsDir := filepath.Join(root, "brain", id, ".system_generated", "logs")
	for _, name := range []string{"transcript_full.jsonl", "transcript.jsonl"} {
		p := filepath.Join(logsDir, name)
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
			return p
		}
	}
	return ""
}

// agyTrustArgs prepends a session-scoped --settings override trusting dirs
// (merged with any existing trustedWorkspaces from settings.json) so agy
// opens a k2so worktree without prompting for workspace trust or mutating
// the locked settings.json file.
func agyTrustArgs(home string, dirs []string, args []string) []string {
	if hasAgySettingsFlag(args) {
		return args
	}
	trusted := readAgyTrustedWorkspaces(home)
	for _, d := range dirs {
		trusted = appendUniquePath(trusted, d)
		if real, err := filepath.EvalSymlinks(d); err == nil {
			trusted = appendUniquePath(trusted, real)
		}
	}
	if len(trusted) == 0 {
		return args
	}
	raw, err := json.Marshal(struct {
		TrustedWorkspaces []string `json:"trustedWorkspaces"`
	}{TrustedWorkspaces: trusted})
	if err != nil {
		return args
	}
	out := make([]string, 0, len(args)+2)
	out = append(out, "--settings", string(raw))
	return append(out, args...)
}

func hasAgySettingsFlag(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if a == "--settings" || strings.HasPrefix(a, "--settings=") {
			return true
		}
	}
	return false
}

func readAgyTrustedWorkspaces(home string) []string {
	body, err := os.ReadFile(filepath.Join(agyStateDir(home), "settings.json"))
	if err != nil {
		return nil
	}
	var cfg struct {
		TrustedWorkspaces []string `json:"trustedWorkspaces"`
	}
	if json.Unmarshal(body, &cfg) != nil {
		return nil
	}
	var out []string
	for _, p := range cfg.TrustedWorkspaces {
		out = appendUniquePath(out, p)
	}
	return out
}

func appendUniquePath(list []string, p string) []string {
	if p == "" {
		return list
	}
	p = filepath.Clean(p)
	if !filepath.IsAbs(p) || slices.Contains(list, p) {
		return list
	}
	return append(list, p)
}
