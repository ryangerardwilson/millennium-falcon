package memory

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// HarvestOptions controls recency cutoff and per-run batch size for HarvestWithOptions.
type HarvestOptions struct {
	MaxAgeHours int
	MaxSessions int
	All         bool
}

// HarvestReport summarizes one l337 harvest run.
type HarvestReport struct {
	SessionsScanned int      `json:"sessions_scanned"`
	SessionsSkipped int      `json:"sessions_skipped"`
	Observations    int      `json:"observations"`
	Keys            []string `json:"keys,omitempty"`
}

// DreamReport summarizes one l337 dream run.
type DreamReport struct {
	ScopesProcessed []string `json:"scopes_processed,omitempty"`
	ScopesSkipped   []string `json:"scopes_skipped,omitempty"`
	TopicsWritten   int      `json:"topics_written"`
	InboxArchived   int      `json:"inbox_archived"`
}

type harvestResponse struct {
	Observations []struct {
		Scope string `json:"scope"`
		Kind  string `json:"kind"`
		Title string `json:"title"`
		Body  string `json:"body"`
	} `json:"observations"`
}

type dreamResponse struct {
	Topics []struct {
		Slug    string `json:"slug"`
		Content string `json:"content"`
	} `json:"topics"`
	DeleteTopics []string `json:"delete_topics"`
}

// Harvest scans recent agent transcripts using the engine's configured
// recency window (default 120 hours) and per-run session cap (default 10).
func (e *Engine) Harvest(ctx context.Context) (HarvestReport, error) {
	return e.HarvestWithOptions(ctx, HarvestOptions{
		MaxAgeHours: e.cfg.HarvestMaxAgeHours,
		MaxSessions: e.cfg.HarvestMaxSessions,
	})
}

// HarvestWithOptions scans unread transcripts newest-first, catches up stale
// or automated-noise transcripts without calling the worker, and harvests up to
// opts.MaxSessions recent sessions into observations/_inbox/.
func (e *Engine) HarvestWithOptions(ctx context.Context, opts HarvestOptions) (HarvestReport, error) {
	deltas, err := e.DiscoverDeltas()
	if err != nil {
		return HarvestReport{}, err
	}
	var cutoff time.Time
	if !opts.All && opts.MaxAgeHours > 0 {
		cutoff = time.Now().Add(-time.Duration(opts.MaxAgeHours) * time.Hour)
	}
	maxSessions := opts.MaxSessions
	if opts.All {
		maxSessions = 0
	}
	var report HarvestReport
	touchedScopes := map[string]bool{}
	for _, d := range deltas {
		stale := !cutoff.IsZero() && !d.ModTime.IsZero() && d.ModTime.Before(cutoff)
		if d.IsInternal || len(d.Turns) == 0 || stale || isNoiseSession(d) {
			report.SessionsSkipped++
			_ = e.setCursor(cursorRow{
				Agent: d.Agent, SessionID: d.SessionID, SourcePath: d.SourcePath,
				ByteOffset: d.NewOffset, LineCount: d.NewLines, Cwd: d.Cwd,
			})
			continue
		}
		if maxSessions > 0 && report.SessionsScanned >= maxSessions {
			continue
		}
		report.SessionsScanned++
		wsScope := e.WorkspaceScopeForDir(d.Cwd)
		prompt := buildHarvestPrompt(d, wsScope)
		raw, err := e.worker.Run(ctx, prompt)
		if err != nil {
			return report, fmt.Errorf("harvest %s/%s: %w", d.Agent, d.SessionID, err)
		}
		var parsed harvestResponse
		if err := decodeJSONPayload(raw, &parsed); err != nil {
			return report, fmt.Errorf("harvest %s/%s decode: %w", d.Agent, d.SessionID, err)
		}
		now := time.Now().UTC()
		for _, ob := range parsed.Observations {
			body := strings.TrimSpace(ob.Body)
			if body == "" {
				continue
			}
			scope := resolveObservationScope(ob.Scope, wsScope)
			title := strings.TrimSpace(ob.Title)
			if title == "" {
				title = "Observation"
			}
			kind := strings.TrimSpace(ob.Kind)
			if kind == "" {
				kind = "fact"
			}
			// Deterministic key derived from (agent, session_id, title, body) so retries are idempotent (SO-7).
			id := fmt.Sprintf("%s-%s", d.Agent, shortHash(d.Agent+"|"+d.SessionID+"|"+title+"|"+body))
			key := fmt.Sprintf("%s/observations/_inbox/%s.md", scope, id)
			md := fmt.Sprintf("---\nsource: %s\nsession_id: %s\ncreated_at: %s\nkind: %s\n---\n\n# %s\n\n%s\n",
				d.Agent, d.SessionID, now.Format(time.RFC3339), kind, title, body)
			if err := e.WriteFile(ctx, key, md); err != nil {
				return report, err
			}
			report.Observations++
			report.Keys = append(report.Keys, key)
			touchedScopes[scope] = true
		}
		if err := e.setCursor(cursorRow{
			Agent: d.Agent, SessionID: d.SessionID, SourcePath: d.SourcePath,
			ByteOffset: d.NewOffset, LineCount: d.NewLines, Cwd: d.Cwd,
		}); err != nil {
			return report, err
		}
	}
	for sc := range touchedScopes {
		if err := e.RegenerateScopeIndex(ctx, sc); err != nil {
			return report, err
		}
	}
	if report.SessionsScanned > 0 || report.SessionsSkipped > 0 {
		e.markKeep()
	}
	return report, nil
}

func isNoiseSession(d SessionDelta) bool {
	cwd := filepath.ToSlash(strings.TrimSpace(d.Cwd))
	if cwd == "/tmp" || strings.HasPrefix(cwd, "/tmp/") {
		return true
	}
	if strings.Contains(cwd, "/.local/state/tesseract/slack") {
		return true
	}
	return false
}

func resolveObservationScope(requested, wsScope string) string {
	req := strings.ToLower(strings.TrimSpace(requested))
	if req == "workspace" && wsScope != "" {
		return wsScope
	}
	return GlobalScope
}

func buildHarvestPrompt(d SessionDelta, wsScope string) string {
	var b strings.Builder
	b.WriteString(InternalSentinel + "\n")
	b.WriteString("You are l337's background memory extractor. Review the coding-agent session turns below and extract ONLY durable, reusable items.\n\n")
	b.WriteString("Extract:\n")
	b.WriteString("- Operator habits, personal tastes, communication style, recurring workflows, and explicit corrections the operator gave the agent (scope: \"global\" when cross-project).\n")
	b.WriteString("- Durable architectural decisions and the reasoning behind them (scope: \"workspace\" when repo-specific).\n")
	b.WriteString("- Non-obvious project facts (subsystem locations, test/build quirks, conventions not already obvious in repo docs).\n\n")
	b.WriteString("Skip completely:\n")
	b.WriteString("- Ephemeral task progress, transient errors, tentative guesses, secrets/tokens/keys/passwords, or file dumps.\n\n")
	fmt.Fprintf(&b, "Agent: %s | Workspace: %s | CWD: %s\n\n", d.Agent, wsScope, d.Cwd)
	b.WriteString("Return STRICT JSON only (no prose outside JSON):\n")
	b.WriteString(`{"observations":[{"scope":"global|workspace","kind":"habit|decision|fact","title":"short title","body":"concise durable markdown note"}]}` + "\n")
	b.WriteString("If nothing durable is present, return {\"observations\":[]}.\n\n")
	b.WriteString("TRANSCRIPT TURNS:\n")
	const maxChars = 16000
	used := 0
	for _, t := range d.Turns {
		chunk := fmt.Sprintf("[%s]: %s\n\n", t.Role, truncateText(t.Text, 2500))
		if used+len(chunk) > maxChars {
			break
		}
		b.WriteString(chunk)
		used += len(chunk)
	}
	return b.String()
}

func truncateText(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "...(truncated)"
}

// Dream consolidates observations/_inbox/ into topics/*.md for every eligible scope.
func (e *Engine) Dream(ctx context.Context, force bool, scopeFilter string) (DreamReport, error) {
	scopes, err := e.ListScopes()
	if err != nil {
		return DreamReport{}, err
	}
	var report DreamReport
	for _, sc := range scopes {
		if scopeFilter != "" && scopeFilter != "all" && sc != scopeFilter {
			continue
		}
		files, err := e.ListFiles(sc)
		if err != nil {
			return report, err
		}
		var topics, inbox []Entry
		for _, f := range files {
			switch f.Kind {
			case "topic":
				topics = append(topics, f)
			case "inbox":
				inbox = append(inbox, f)
			}
		}
		if len(inbox) == 0 {
			continue
		}
		if !force && !e.dreamGateOpen(sc, len(inbox)) {
			report.ScopesSkipped = append(report.ScopesSkipped, sc)
			continue
		}
		prompt := e.buildDreamPrompt(sc, topics, inbox)
		raw, err := e.worker.Run(ctx, prompt)
		if err != nil {
			return report, fmt.Errorf("dream %s: %w", sc, err)
		}
		var parsed dreamResponse
		if err := decodeJSONPayload(raw, &parsed); err != nil {
			return report, fmt.Errorf("dream %s decode: %w", sc, err)
		}
		for _, t := range parsed.Topics {
			slug := slugify(strings.TrimSuffix(t.Slug, ".md"))
			if slug == "" || strings.TrimSpace(t.Content) == "" {
				continue
			}
			key := fmt.Sprintf("%s/topics/%s.md", sc, slug)
			if err := e.WriteFile(ctx, key, strings.TrimSpace(t.Content)+"\n"); err != nil {
				return report, err
			}
			report.TopicsWritten++
		}
		for _, delSlug := range parsed.DeleteTopics {
			slug := slugify(strings.TrimSuffix(delSlug, ".md"))
			if slug == "" {
				continue
			}
			_ = e.DeleteFile(ctx, fmt.Sprintf("%s/topics/%s.md", sc, slug))
		}
		for _, ob := range inbox {
			content, err := e.ReadFile(ob.Key)
			if err != nil {
				continue
			}
			archiveKey := fmt.Sprintf("%s/archive/%s", sc, filepath.Base(ob.Key))
			if err := e.WriteFile(ctx, archiveKey, content); err != nil {
				return report, err
			}
			if err := e.DeleteFile(ctx, ob.Key); err != nil {
				return report, err
			}
			report.InboxArchived++
		}
		if err := e.RegenerateScopeIndex(ctx, sc); err != nil {
			return report, err
		}
		if err := e.recordDream(sc, len(inbox)); err != nil {
			return report, err
		}
		report.ScopesProcessed = append(report.ScopesProcessed, sc)
	}
	if len(report.ScopesProcessed) > 0 {
		e.markKeep()
	}
	return report, nil
}

func (e *Engine) dreamGateOpen(scope string, inboxCount int) bool {
	if inboxCount >= e.cfg.DreamMinObs {
		return true
	}
	last, ok, err := e.lastDreamTime(scope)
	if err != nil || !ok {
		return inboxCount >= e.cfg.DreamMinObs
	}
	return time.Since(last) >= time.Duration(e.cfg.DreamMinHours)*time.Hour
}

func (e *Engine) buildDreamPrompt(scope string, topics, inbox []Entry) string {
	var b strings.Builder
	b.WriteString(InternalSentinel + "\n")
	fmt.Fprintf(&b, "You are l337's memory consolidator (/dream) for scope %q.\n", scope)
	b.WriteString("Fold the pending inbox observations into a small, clean, deduplicated set of curated Markdown topic files.\n")
	b.WriteString("Rules:\n")
	b.WriteString("- Preserve durable facts, decisions, and operator habits; newer corrections override older notes.\n")
	b.WriteString("- Keep each topic focused on one clear subject (e.g., habits, coding-style, testing, architecture).\n")
	b.WriteString("- Omit secrets, transient task state, and redundant phrasing.\n")
	b.WriteString("- Return ONLY topics you created or modified; unchanged topics do not need to be returned.\n\n")
	b.WriteString("Return STRICT JSON only:\n")
	b.WriteString(`{"topics":[{"slug":"topic-slug","content":"# Topic Title\n\n- ..."}],"delete_topics":[]}` + "\n\n")

	if len(topics) > 0 {
		b.WriteString("EXISTING TOPICS:\n")
		for _, t := range topics {
			body, _ := e.ReadFile(t.Key)
			fmt.Fprintf(&b, "=== %s ===\n%s\n\n", filepath.Base(t.Key), truncateText(body, 4000))
		}
	}
	b.WriteString("PENDING INBOX OBSERVATIONS:\n")
	for _, ob := range inbox {
		body, _ := e.ReadFile(ob.Key)
		fmt.Fprintf(&b, "=== %s ===\n%s\n\n", filepath.Base(ob.Key), truncateText(body, 2500))
	}
	return b.String()
}

// ImportGrok migrates existing Markdown topics and observations from ~/.grok/memory-v2.
func (e *Engine) ImportGrok(ctx context.Context, grokDir string) (int, error) {
	if strings.TrimSpace(grokDir) == "" {
		grokDir = filepath.Join(e.cfg.HomeDir, ".grok", "memory-v2")
	}
	if _, err := os.Stat(grokDir); errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	imported := 0
	touchedScopes := map[string]bool{}
	err := filepath.WalkDir(grokDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		if d.Name() == "MEMORY.md" {
			return nil
		}
		rel, err := filepath.Rel(grokDir, path)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		scope, kind := classifyKey(key)
		if scope == "" || (kind != "topic" && kind != "inbox") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil || strings.TrimSpace(string(raw)) == "" {
			return nil
		}
		if err := e.WriteFile(ctx, key, string(raw)); err != nil {
			return err
		}
		imported++
		touchedScopes[scope] = true
		return nil
	})
	if err != nil {
		return imported, err
	}
	for sc := range touchedScopes {
		if err := e.RegenerateScopeIndex(ctx, sc); err != nil {
			return imported, err
		}
	}
	return imported, nil
}
