package memory

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Turn is one normalized user or assistant message from an agent transcript.
type Turn struct {
	Role string
	Text string
}

// SessionDelta is the new unread slice of one agent session transcript.
type SessionDelta struct {
	Agent      string
	SessionID  string
	SourcePath string
	Cwd        string
	ModTime    time.Time
	NewOffset  int64
	NewLines   int
	Turns      []Turn
	IsInternal bool
}

// DiscoverDeltas scans all four agent transcript directories under homeDir and
// returns every session that has unread turns beyond its SQLite cursor.
func (e *Engine) DiscoverDeltas() ([]SessionDelta, error) {
	var all []SessionDelta
	home := e.cfg.HomeDir
	if d, err := e.scanClaude(home); err == nil {
		all = append(all, d...)
	}
	if d, err := e.scanCodex(home); err == nil {
		all = append(all, d...)
	}
	if d, err := e.scanGrok(home); err == nil {
		all = append(all, d...)
	}
	if d, err := e.scanAgy(home); err == nil {
		all = append(all, d...)
	}
	sort.Slice(all, func(i, j int) bool {
		if !all[i].ModTime.Equal(all[j].ModTime) {
			return all[i].ModTime.After(all[j].ModTime)
		}
		return all[i].SourcePath < all[j].SourcePath
	})
	return all, nil
}

func (e *Engine) scanClaude(home string) ([]SessionDelta, error) {
	root := filepath.Join(home, ".claude", "projects")
	var deltas []SessionDelta
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".jsonl") {
			return nil
		}
		sessionID := strings.TrimSuffix(d.Name(), ".jsonl")
		delta, ok := e.readIncremental("claude", sessionID, path, "", parseClaudeLine)
		if ok {
			deltas = append(deltas, delta)
		}
		return nil
	})
	return deltas, err
}

func (e *Engine) scanCodex(home string) ([]SessionDelta, error) {
	root := filepath.Join(home, ".codex", "sessions")
	var deltas []SessionDelta
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".jsonl") {
			return nil
		}
		sessionID := strings.TrimSuffix(d.Name(), ".jsonl")
		delta, ok := e.readIncremental("codex", sessionID, path, "", parseCodexLine)
		if ok {
			deltas = append(deltas, delta)
		}
		return nil
	})
	return deltas, err
}

func (e *Engine) scanGrok(home string) ([]SessionDelta, error) {
	root := filepath.Join(home, ".grok", "sessions")
	var deltas []SessionDelta
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "chat_history.jsonl" {
			return nil
		}
		sessionDir := filepath.Dir(path)
		sessionID := filepath.Base(sessionDir)
		encodedCwd := filepath.Base(filepath.Dir(sessionDir))
		cwd, _ := url.PathUnescape(encodedCwd)
		delta, ok := e.readIncremental("grok", sessionID, path, cwd, parseGrokLine)
		if ok {
			deltas = append(deltas, delta)
		}
		return nil
	})
	return deltas, err
}

func (e *Engine) scanAgy(home string) ([]SessionDelta, error) {
	base := filepath.Join(home, ".gemini", "antigravity-cli")
	brainDir := filepath.Join(base, "brain")
	wsMap := loadAgyWorkspaces(filepath.Join(base, "conversation_summaries.db"))
	entries, err := os.ReadDir(brainDir)
	if err != nil {
		return nil, err
	}
	var deltas []SessionDelta
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		sessionID := entry.Name()
		path := filepath.Join(brainDir, sessionID, ".system_generated", "logs", "transcript.jsonl")
		if _, err := os.Stat(path); err != nil {
			continue
		}
		delta, ok := e.readIncremental("agy", sessionID, path, wsMap[sessionID], parseAgyLine)
		if ok {
			deltas = append(deltas, delta)
		}
	}
	return deltas, nil
}

func loadAgyWorkspaces(dbPath string) map[string]string {
	out := map[string]string{}
	if _, err := os.Stat(dbPath); err != nil {
		return out
	}
	db, err := sql.Open("sqlite", dbPath+"?mode=ro&_pragma=busy_timeout(1000)")
	if err != nil {
		return out
	}
	defer db.Close()
	rows, err := db.Query(`SELECT conversation_id, workspace_uris FROM conversation_summaries`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id, uris string
		if rows.Scan(&id, &uris) != nil {
			continue
		}
		if cwd := firstWorkspaceURI(uris); cwd != "" {
			out[id] = cwd
		}
	}
	return out
}

func firstWorkspaceURI(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var list []string
	if strings.HasPrefix(raw, "[") && json.Unmarshal([]byte(raw), &list) == nil && len(list) > 0 {
		return cleanFileURI(list[0])
	}
	parts := strings.Split(raw, ",")
	return cleanFileURI(parts[0])
}

func cleanFileURI(u string) string {
	u = strings.TrimSpace(strings.Trim(u, `"`))
	if strings.HasPrefix(u, "file://") {
		if parsed, err := url.Parse(u); err == nil && parsed.Path != "" {
			return parsed.Path
		}
		return strings.TrimPrefix(u, "file://")
	}
	return u
}

type lineParser func(line []byte) (turn *Turn, cwd string, internal bool)

func (e *Engine) readIncremental(agent, sessionID, path, defaultCwd string, parse lineParser) (SessionDelta, bool) {
	info, err := os.Stat(path)
	if err != nil || info.Size() == 0 {
		return SessionDelta{}, false
	}
	cur, hasCur, err := e.getCursor(agent, sessionID)
	if err != nil {
		return SessionDelta{}, false
	}
	offset := int64(0)
	lines := 0
	cwd := defaultCwd
	if hasCur {
		if info.Size() <= cur.ByteOffset {
			return SessionDelta{}, false
		}
		offset = cur.ByteOffset
		lines = cur.LineCount
		if cwd == "" {
			cwd = cur.Cwd
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return SessionDelta{}, false
	}
	defer f.Close()
	if offset > 0 {
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return SessionDelta{}, false
		}
	}
	reader := bufio.NewReaderSize(f, 256*1024)
	delta := SessionDelta{
		Agent:      agent,
		SessionID:  sessionID,
		SourcePath: path,
		Cwd:        cwd,
		ModTime:    info.ModTime(),
	}
	readBytes := offset
	for {
		raw, readErr := reader.ReadBytes('\n')
		if len(raw) > 0 {
			if !strings.HasSuffix(string(raw), "\n") && readErr == io.EOF {
				break // avoid partial line still being written
			}
			readBytes += int64(len(raw))
			lines++
			turn, lineCwd, internal := parse(raw)
			if internal {
				delta.IsInternal = true
			}
			if lineCwd != "" && delta.Cwd == "" {
				delta.Cwd = lineCwd
			}
			if turn != nil && strings.TrimSpace(turn.Text) != "" {
				if strings.Contains(turn.Text, InternalSentinel) {
					delta.IsInternal = true
				}
				delta.Turns = append(delta.Turns, *turn)
			}
		}
		if readErr != nil {
			break
		}
	}
	delta.NewOffset = readBytes
	delta.NewLines = lines
	if readBytes == offset {
		return SessionDelta{}, false
	}
	return delta, true
}

func parseClaudeLine(line []byte) (*Turn, string, bool) {
	var row struct {
		Type        string `json:"type"`
		IsSidechain bool   `json:"isSidechain"`
		Cwd         string `json:"cwd"`
		Message     struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &row) != nil || row.IsSidechain {
		return nil, "", false
	}
	if row.Type != "user" && row.Type != "assistant" {
		return nil, row.Cwd, false
	}
	text := extractTextBlocks(row.Message.Content)
	if text == "" {
		return nil, row.Cwd, false
	}
	return &Turn{Role: row.Type, Text: text}, row.Cwd, strings.Contains(text, InternalSentinel)
}

func parseCodexLine(line []byte) (*Turn, string, bool) {
	var row struct {
		Type    string `json:"type"`
		Payload struct {
			Type    string          `json:"type"`
			Role    string          `json:"role"`
			Cwd     string          `json:"cwd"`
			Content json.RawMessage `json:"content"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &row) != nil {
		return nil, "", false
	}
	if row.Type == "session_meta" {
		return nil, row.Payload.Cwd, false
	}
	if row.Type != "response_item" || row.Payload.Type != "message" {
		return nil, "", false
	}
	if row.Payload.Role != "user" && row.Payload.Role != "assistant" {
		return nil, "", false
	}
	text := extractTextBlocks(row.Payload.Content)
	if text == "" {
		return nil, "", false
	}
	return &Turn{Role: row.Payload.Role, Text: text}, "", strings.Contains(text, InternalSentinel)
}

func parseGrokLine(line []byte) (*Turn, string, bool) {
	var row struct {
		Type            string          `json:"type"`
		SyntheticReason string          `json:"synthetic_reason"`
		Content         json.RawMessage `json:"content"`
	}
	if json.Unmarshal(line, &row) != nil || row.SyntheticReason != "" {
		return nil, "", false
	}
	if row.Type != "user" && row.Type != "assistant" {
		return nil, "", false
	}
	text := extractTextBlocks(row.Content)
	if text == "" {
		return nil, "", false
	}
	return &Turn{Role: row.Type, Text: text}, "", strings.Contains(text, InternalSentinel)
}

func parseAgyLine(line []byte) (*Turn, string, bool) {
	var row struct {
		Type    string `json:"type"`
		Source  string `json:"source"`
		Content string `json:"content"`
	}
	if json.Unmarshal(line, &row) != nil {
		return nil, "", false
	}
	text := strings.TrimSpace(row.Content)
	if text == "" {
		return nil, "", false
	}
	switch row.Type {
	case "USER_INPUT":
		text = stripUserRequestTags(text)
		return &Turn{Role: "user", Text: text}, "", strings.Contains(text, InternalSentinel)
	case "PLANNER_RESPONSE":
		return &Turn{Role: "assistant", Text: text}, "", false
	}
	return nil, "", false
}

func stripUserRequestTags(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "<USER_REQUEST>")
	if idx := strings.Index(s, "</USER_REQUEST>"); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

func extractTextBlocks(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var plain string
	if json.Unmarshal(raw, &plain) == nil {
		return strings.TrimSpace(plain)
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) == nil {
		var parts []string
		for _, b := range blocks {
			if (b.Type == "text" || b.Type == "input_text" || b.Type == "output_text" || b.Type == "") && strings.TrimSpace(b.Text) != "" {
				parts = append(parts, strings.TrimSpace(b.Text))
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}
