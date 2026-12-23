package harness

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// handoffMaxChars bounds the opening prompt built for a cross-agent or agy
// continuation so it fits comfortably inside CLI limits and target context.
const handoffMaxChars = 24000

type conversationTurn struct {
	Role string
	Text string
}

// readJSONLLines calls fn for every non-empty line in path without a fixed
// scanner token ceiling, so large tool-output lines never abort parsing.
func readJSONLLines(path string, fn func(line []byte)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 64*1024)
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 {
			trimmed := strings.TrimSpace(string(line))
			if trimmed != "" {
				fn([]byte(trimmed))
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func readClaudeTurns(path string) ([]conversationTurn, error) {
	var turns []conversationTurn
	err := readJSONLLines(path, func(line []byte) {
		var rec struct {
			Type            string `json:"type"`
			IsSidechain     bool   `json:"isSidechain"`
			IsAPIError      bool   `json:"isApiErrorMessage"`
			Message         struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(line, &rec) != nil || rec.IsSidechain || rec.IsAPIError {
			return
		}
		if rec.Type != "user" && rec.Type != "assistant" {
			return
		}
		text := extractTextBlocks(rec.Message.Content, "text")
		if text != "" {
			turns = append(turns, conversationTurn{Role: rec.Type, Text: text})
		}
	})
	return turns, err
}

func readCodexTurns(path string) ([]conversationTurn, error) {
	var turns []conversationTurn
	err := readJSONLLines(path, func(line []byte) {
		var rec struct {
			Type    string `json:"type"`
			Payload struct {
				Type    string          `json:"type"`
				Role    string          `json:"role"`
				Content json.RawMessage `json:"content"`
			} `json:"payload"`
		}
		if json.Unmarshal(line, &rec) != nil || rec.Type != "response_item" || rec.Payload.Type != "message" {
			return
		}
		if rec.Payload.Role != "user" && rec.Payload.Role != "assistant" {
			return
		}
		want := "output_text"
		if rec.Payload.Role == "user" {
			want = "input_text"
		}
		text := extractTextBlocks(rec.Payload.Content, want)
		if rec.Payload.Role == "user" && isCodexBoilerplate(text) {
			return
		}
		if text != "" {
			turns = append(turns, conversationTurn{Role: rec.Payload.Role, Text: text})
		}
	})
	return turns, err
}

func isCodexBoilerplate(text string) bool {
	trimmed := strings.TrimSpace(text)
	return strings.HasPrefix(trimmed, "# AGENTS.md instructions") ||
		strings.HasPrefix(trimmed, "<environment_context>") ||
		strings.HasPrefix(trimmed, "<INSTRUCTIONS>")
}

// grokHostTranscript is the Grok Build transcript for a resumed session id.
// Super and direct Grok Build sessions store their JSONL transcript here.
func grokHostTranscript(home, id string) (string, error) {
	return grokHostTranscriptIn(filepath.Join(home, ".grok"), id)
}

func grokHostTranscriptIn(grokDir, id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("grok resume id is empty")
	}
	matches, err := filepath.Glob(filepath.Join(grokDir, "agent-host", "projects", "*", "agent-transcripts", id, id+".jsonl"))
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("grok keeps no transcript for %s", id)
	}
	return matches[0], nil
}

func readGrokHostTurns(path string) ([]conversationTurn, error) {
	var turns []conversationTurn
	err := readJSONLLines(path, func(line []byte) {
		var rec struct {
			Role    string `json:"role"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(line, &rec) != nil {
			return
		}
		if rec.Role != "user" && rec.Role != "assistant" {
			return
		}
		text := extractTextBlocks(rec.Message.Content, "text")
		if text != "" {
			turns = append(turns, conversationTurn{Role: rec.Role, Text: text})
		}
	})
	if err != nil {
		return nil, err
	}
	if len(turns) == 0 {
		return nil, fmt.Errorf("grok transcript %s has no user or assistant turns", path)
	}
	return turns, nil
}

func readGrokTurns(sessionDir string) ([]conversationTurn, error) {
	if sessionDir == "" {
		return nil, fmt.Errorf("grok session has no transcript directory")
	}
	chatPath := filepath.Join(sessionDir, "chat_history.jsonl")
	if info, err := os.Stat(chatPath); err == nil && info.Mode().IsRegular() {
		turns, err := readGrokChatHistory(chatPath)
		if err != nil {
			return nil, err
		}
		if len(turns) > 0 {
			return turns, nil
		}
	}
	updatesPath := filepath.Join(sessionDir, "updates.jsonl")
	if info, err := os.Stat(updatesPath); err == nil && info.Mode().IsRegular() {
		return readGrokUpdates(updatesPath)
	}
	return nil, fmt.Errorf("grok keeps no readable conversation in %s", sessionDir)
}

func readGrokChatHistory(path string) ([]conversationTurn, error) {
	var turns []conversationTurn
	err := readJSONLLines(path, func(line []byte) {
		var rec struct {
			Type            string          `json:"type"`
			SyntheticReason string          `json:"synthetic_reason"`
			Content         json.RawMessage `json:"content"`
		}
		if json.Unmarshal(line, &rec) != nil || rec.SyntheticReason != "" {
			return
		}
		if rec.Type != "user" && rec.Type != "assistant" {
			return
		}
		text := extractTextBlocks(rec.Content, "text")
		if text != "" {
			turns = append(turns, conversationTurn{Role: rec.Type, Text: text})
		}
	})
	return turns, err
}

func readGrokUpdates(path string) ([]conversationTurn, error) {
	var turns []conversationTurn
	err := readJSONLLines(path, func(line []byte) {
		var rec struct {
			Method string `json:"method"`
			Params struct {
				Update struct {
					SessionUpdate string          `json:"sessionUpdate"`
					Content       json.RawMessage `json:"content"`
				} `json:"update"`
			} `json:"params"`
		}
		if json.Unmarshal(line, &rec) != nil || rec.Method != "session/update" {
			return
		}
		role := ""
		switch rec.Params.Update.SessionUpdate {
		case "user_message_chunk":
			role = "user"
		case "agent_message_chunk":
			role = "assistant"
		default:
			return
		}
		text := extractChunkText(rec.Params.Update.Content)
		if text == "" {
			return
		}
		if n := len(turns); n > 0 && turns[n-1].Role == role {
			turns[n-1].Text += text
		} else {
			turns = append(turns, conversationTurn{Role: role, Text: text})
		}
	})
	return turns, err
}

func extractChunkText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var obj struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &obj) == nil && (obj.Type == "" || obj.Type == "text") {
		return obj.Text
	}
	return ""
}

func readAgyTurns(path string) ([]conversationTurn, error) {
	var turns []conversationTurn
	err := readJSONLLines(path, func(line []byte) {
		var rec struct {
			Type    string `json:"type"`
			Content string `json:"content"`
		}
		if json.Unmarshal(line, &rec) != nil {
			return
		}
		text := strings.TrimSpace(rec.Content)
		if text == "" {
			return
		}
		switch rec.Type {
		case "USER_INPUT":
			turns = append(turns, conversationTurn{Role: "user", Text: text})
		case "PLANNER_RESPONSE":
			turns = append(turns, conversationTurn{Role: "assistant", Text: text})
		}
	})
	return turns, err
}

// extractTextBlocks reads a JSON string or a JSON array of {type, text} blocks,
// keeping only blocks whose type equals wantType.
func extractTextBlocks(raw json.RawMessage, wantType string) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		if b.Type == wantType {
			if t := strings.TrimSpace(b.Text); t != "" {
				parts = append(parts, t)
			}
		}
	}
	return strings.Join(parts, "\n")
}

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`),
	regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
	regexp.MustCompile(`\b(?:sk-ant-|sk-proj-|sk-|xai-|glpat-|ops_|op_)[A-Za-z0-9_-]{16,}\b`),
	regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}\b`),
	regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`),
	regexp.MustCompile(`\bxox[bapr]-[0-9A-Za-z-]{10,}\b`),
	regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`),
	regexp.MustCompile(`(?i)\b(Bearer|Basic)\s+[A-Za-z0-9._~+/=-]{12,}`),
	regexp.MustCompile(`\b([a-z][a-z0-9+.-]*://)([^/\s:@]+):([^/\s@]+)@`),
	regexp.MustCompile(`(?i)\b([A-Z0-9_]*(?:API_KEY|SECRET|TOKEN|PASSWORD|PASSWD|PRIVATE_KEY|CREDENTIAL|ACCESS_KEY)[A-Z0-9_]*)\s*([=:])\s*['"]?([^\s'"]{6,})['"]?`),
}

// redactSecrets replaces recognizable credentials, tokens, private keys, and
// secret assignments with [REDACTED].
func redactSecrets(text string) string {
	out := secretPatterns[0].ReplaceAllString(text, "[REDACTED]")
	for _, re := range secretPatterns[1:8] {
		out = re.ReplaceAllString(out, "[REDACTED]")
	}
	out = secretPatterns[8].ReplaceAllString(out, "$1 [REDACTED]")
	out = secretPatterns[9].ReplaceAllString(out, "$1[REDACTED]@")
	out = secretPatterns[10].ReplaceAllString(out, "$1$2[REDACTED]")
	return out
}

// formatHandoff turns extracted user/assistant turns into a bounded, redacted
// opening prompt for targetAgent.
func formatHandoff(sourceAgent, targetAgent string, turns []conversationTurn) (string, error) {
	cleaned := compactTurns(turns)
	if len(cleaned) == 0 {
		return "", fmt.Errorf("%s conversation has no usable user or assistant turns to fork", sourceAgent)
	}
	header := fmt.Sprintf(
		"Continue this work originally started in %s (now continuing in %s). "+
			"Below are the redacted user and assistant turns from that conversation. "+
			"Pick up where it left off without repeating completed steps.\n\n",
		sourceAgent, targetAgent,
	)
	budget := handoffMaxChars - len(header)
	body := fitTurns(cleaned, budget)
	return header + body, nil
}

func compactTurns(turns []conversationTurn) []conversationTurn {
	var out []conversationTurn
	for _, t := range turns {
		text := strings.TrimSpace(redactSecrets(t.Text))
		if text == "" {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Role == t.Role {
			out[n-1].Text += "\n\n" + text
			continue
		}
		out = append(out, conversationTurn{Role: t.Role, Text: text})
	}
	return out
}

func renderTurn(t conversationTurn) string {
	label := "User"
	if t.Role == "assistant" {
		label = "Assistant"
	}
	return label + ":\n" + t.Text
}

func fitTurns(turns []conversationTurn, budget int) string {
	rendered := make([]string, len(turns))
	total := 0
	for i, t := range turns {
		rendered[i] = renderTurn(t)
		total += len(rendered[i]) + 2
	}
	if total <= budget {
		return strings.Join(rendered, "\n\n")
	}
	const marker = "\n\n[... earlier turns omitted ...]\n\n"
	first := ""
	start := 0
	if turns[0].Role == "user" {
		first = trimMiddle(rendered[0], budget/3)
		start = 1
	}
	avail := budget - len(first) - len(marker)
	var tail []string
	used := 0
	for i := len(rendered) - 1; i >= start; i-- {
		block := rendered[i]
		if len(tail) == 0 && len(block) > avail {
			tail = append(tail, trimTail(block, avail))
			break
		}
		if used+len(block)+2 > avail {
			break
		}
		tail = append(tail, block)
		used += len(block) + 2
	}
	for i, j := 0, len(tail)-1; i < j; i, j = i+1, j-1 {
		tail[i], tail[j] = tail[j], tail[i]
	}
	if first == "" {
		return "[... earlier turns omitted ...]\n\n" + strings.Join(tail, "\n\n")
	}
	if len(tail) == 0 {
		return first
	}
	return first + marker + strings.Join(tail, "\n\n")
}

func trimMiddle(s string, maxLen int) string {
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	if maxLen < 40 {
		return s[:maxLen]
	}
	half := (maxLen - 16) / 2
	return s[:half] + "\n...[trimmed]...\n" + s[len(s)-half:]
}

func trimTail(s string, maxLen int) string {
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	if maxLen < 20 {
		return s[len(s)-maxLen:]
	}
	return "...[trimmed]...\n" + s[len(s)-(maxLen-16):]
}

// handoffArgs returns the target CLI arguments that start an interactive
// session with prompt as its opening turn.
func handoffArgs(targetAgent, prompt string) []string {
	if targetAgent == "agy" {
		return []string{"--prompt-interactive", prompt}
	}
	return []string{"--", prompt}
}
