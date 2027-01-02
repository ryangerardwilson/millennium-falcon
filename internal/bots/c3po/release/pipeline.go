package release

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/c3po/contract"
	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

// ReleaseStatus enumerates allowed publish statuses (TY-7).
type ReleaseStatus string

const (
	StatusDraft     ReleaseStatus = "draft"
	StatusPublished ReleaseStatus = "published"
)

// SelectionDecision enumerates Stage 1 selector outcomes (TY-7).
type SelectionDecision string

const (
	DecisionPublish SelectionDecision = "publish"
	DecisionSkip    SelectionDecision = "skip"
)

// ReleasePayload aliases the OpenAPI-generated Release wire contract (AP-8, TY-9).
type ReleasePayload = contract.Release

// PublishedRelease aliases the OpenAPI-generated Release wire contract (AP-8, TY-9).
type PublishedRelease = contract.Release

// Publisher abstracts the ryangerardwilson.com admin API for testing.
type Publisher interface {
	RecentTitles(limit int) ([]string, error)
	PublishedForDate(dateKey string) (PublishedRelease, bool, error)
	PublishRelease(in ReleasePayload) (PublishedRelease, error)
}

// Selection is the Stage 1 story-selector agent output.
type Selection struct {
	Decision     string   `json:"decision"` // "publish" or "skip"
	Reason       string   `json:"reason"`
	Angle        string   `json:"angle"`
	SelectedSHAs []string `json:"selected_shas"`
}

// ArticleDraft is the Stage 2 author agent output.
type ArticleDraft struct {
	Title    string   `json:"title"`
	Subtitle string   `json:"subtitle"`
	Slug     string   `json:"slug"`
	Body     string   `json:"body"`
	Tags     []string `json:"tags"`
	Repos    []string `json:"repos"`
	Minutes  int      `json:"minutes"`
}

// RunOptions parameterizes one release-notes pipeline execution.
type RunOptions struct {
	DryRun  bool
	Draft   bool
	Force   bool
	DateKey string
	Since   time.Duration
	Now     time.Time
}

// RunResult summarizes the outcome of a pipeline run.
type RunResult struct {
	DateKey      string
	Decision     string // "published", "draft", "dry-run", "skip"
	Reason       string
	CommitCount  int
	ArtifactDir  string
	Slug         string
	Title        string
	Status       string
	Warnings     []string
}

// Pipeline wires harvesting, editorial prompts, agent authoring, redaction
// verification, artifact persistence, and publishing.
type Pipeline struct {
	Layout    paths.Layout
	Config    coreconfig.C3POReleaseNotesConfig
	Harvester *Harvester
	Worker    Worker
	Publisher Publisher
}

// Run executes the complete daily release-notes pipeline.
func (p *Pipeline) Run(ctx context.Context, opts RunOptions) (RunResult, error) {
	eff := p.Config.Effective()
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	dateKey := strings.TrimSpace(opts.DateKey)
	if dateKey == "" {
		dateKey = now.Format("2006-01-02")
	}
	lookback := opts.Since
	if lookback <= 0 {
		lookback = time.Duration(eff.LookbackHours) * time.Hour
	}
	since := now.Add(-lookback)

	endStatus := beginRunStatus(p.Layout, "c3po release")
	defer endStatus()

	if !opts.DryRun && !opts.Force {
		if skipped, ok := p.checkAlreadyPublished(dateKey); ok {
			return skipped, nil
		}
	}

	edDir := ResolveEditorialDir(p.Layout, eff)
	if _, err := EnsureEditorialDefaults(edDir); err != nil {
		return RunResult{}, err
	}
	ed, err := LoadEditorial(edDir)
	if err != nil {
		return RunResult{}, err
	}

	dos, err := p.Harvester.Harvest(ctx, eff, dateKey, since, now)
	if err != nil {
		return RunResult{}, err
	}
	runDir := filepath.Join(p.Layout.StateDir(), "c3po", "runs", dateKey)
	_ = writeJSONArtifact(filepath.Join(runDir, "dossier.json"), dos)

	res := RunResult{
		DateKey:     dateKey,
		CommitCount: len(dos.Commits),
		ArtifactDir: runDir,
		Warnings:    dos.Warnings,
	}
	if len(dos.Commits) < eff.MinSignalCommits {
		res.Decision = "skip"
		res.Reason = fmt.Sprintf("only %d qualifying commit(s) in last %s (min %d)", len(dos.Commits), lookback, eff.MinSignalCommits)
		return res, nil
	}

	var recent []string
	if p.Publisher != nil {
		recent, _ = p.Publisher.RecentTitles(10)
	}

	sel, err := p.selectStory(ctx, ed, dos, recent)
	if err != nil {
		return res, fmt.Errorf("story selection: %w", err)
	}
	_ = writeJSONArtifact(filepath.Join(runDir, "selection.json"), sel)
	if strings.ToLower(strings.TrimSpace(sel.Decision)) != "publish" {
		res.Decision = "skip"
		res.Reason = sel.Reason
		return res, nil
	}

	selected := filterCommits(dos.Commits, sel.SelectedSHAs)
	if len(selected) == 0 {
		selected = dos.Commits
	}

	draft, err := p.authorAndVerify(ctx, ed, dos, sel, selected, recent)
	if err != nil {
		_ = writeJSONArtifact(filepath.Join(runDir, "rejected.json"), draft)
		return res, err
	}
	_ = writeJSONArtifact(filepath.Join(runDir, "article.json"), draft)
	_ = os.WriteFile(filepath.Join(runDir, "article.md"), []byte(renderMarkdownArtifact(draft)), 0o644)

	res.Title = draft.Title
	res.Slug = draft.Slug
	if opts.DryRun {
		res.Decision = "dry-run"
		res.Status = "dry-run"
		res.Reason = sel.Reason
		return res, nil
	}

	status := "published"
	if opts.Draft || strings.EqualFold(eff.PublishMode, "draft") {
		status = "draft"
	}
	if p.Publisher == nil {
		return res, errors.New("publisher is not configured")
	}
	pub, err := p.Publisher.PublishRelease(ReleasePayload{
		Slug:         draft.Slug,
		DateKey:      dateKey,
		Title:        draft.Title,
		Subtitle:     draft.Subtitle,
		Body:         draft.Body,
		Tags:         draft.Tags,
		Repos:        draft.Repos,
		Minutes:      draft.Minutes,
		Status:       status,
		SourceDigest: dos.SourceDigest,
	})
	if err != nil {
		return res, fmt.Errorf("publish release: %w", err)
	}
	if strings.EqualFold(strings.TrimSpace(pub.Status), string(StatusPublished)) {
		_ = WritePublishedMarker(p.Layout, PublishedMarker{
			DateKey: dateKey,
			Slug:    pub.Slug,
			Title:   pub.Title,
			Status:  pub.Status,
		})
	}
	res.Decision = pub.Status
	res.Status = pub.Status
	res.Slug = pub.Slug
	res.Title = pub.Title
	res.Reason = sel.Reason
	return res, nil
}

func (p *Pipeline) selectStory(ctx context.Context, ed Editorial, dos Dossier, recent []string) (Selection, error) {
	var b strings.Builder
	b.WriteString(ed.Selector + "\n\n")
	b.WriteString(ed.Redaction + "\n\n")
	if len(recent) > 0 {
		b.WriteString("## Recent Published Titles (avoid repeating the same angle)\n")
		for _, t := range recent {
			b.WriteString("- " + t + "\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("## Last 24h Main-Branch Commits (" + dos.DateKey + ")\n")
	for _, c := range dos.Commits {
		label := "PUBLIC (" + c.RepoFullName + ")"
		if c.Visibility == "abstract" {
			label = "ABSTRACT/PRIVATE (do not name repo)"
		}
		fmt.Fprintf(&b, "- [%s] %s | +%d/-%d | %s\n", c.ShortSHA, label, c.Additions, c.Deletions, c.Subject)
		if len(c.OpenSpecDocs) > 0 {
			for _, doc := range c.OpenSpecDocs {
				fmt.Fprintf(&b, "  OpenSpec: %s\n", doc.Path)
			}
		}
	}
	b.WriteString("\nReturn ONLY valid JSON matching this schema:\n")
	b.WriteString(`{"decision":"publish"|"skip","reason":"...","angle":"...","selected_shas":["sha1","sha2"]}` + "\n")

	raw, err := p.Worker.Run(ctx, b.String())
	if err != nil {
		return Selection{}, err
	}
	var sel Selection
	if err := DecodeJSON(raw, &sel); err != nil {
		return Selection{}, err
	}
	return sel, nil
}

func (p *Pipeline) authorAndVerify(
	ctx context.Context,
	ed Editorial,
	dos Dossier,
	sel Selection,
	selected []CommitRecord,
	recent []string,
) (ArticleDraft, error) {
	prompt := buildAuthorPrompt(ed, dos.DateKey, sel, selected, recent)
	raw, err := p.Worker.Run(ctx, prompt)
	if err != nil {
		return ArticleDraft{}, fmt.Errorf("author worker: %w", err)
	}
	var draft ArticleDraft
	if err := DecodeJSON(raw, &draft); err != nil {
		return ArticleDraft{}, fmt.Errorf("decode article draft: %w", err)
	}
	draft.Repos = sanitizePublicRepos(draft.Repos, selected)
	violations := CheckDraft(draft, dos.AbstractTerms)
	if len(violations) == 0 {
		return draft, nil
	}

	// One automatic redaction/quality repair pass before refusing to publish.
	repair := buildRepairPrompt(ed.Redaction, draft, violations)
	raw2, err := p.Worker.Run(ctx, repair)
	if err != nil {
		return draft, fmt.Errorf("redaction repair failed (%s): %w", strings.Join(violations, "; "), err)
	}
	var fixed ArticleDraft
	if err := DecodeJSON(raw2, &fixed); err != nil {
		return draft, fmt.Errorf("decode repaired draft: %w", err)
	}
	fixed.Repos = sanitizePublicRepos(fixed.Repos, selected)
	if remaining := CheckDraft(fixed, dos.AbstractTerms); len(remaining) > 0 {
		return fixed, fmt.Errorf("redaction/quality gate blocked publication: %s", strings.Join(remaining, "; "))
	}
	return fixed, nil
}

func buildAuthorPrompt(ed Editorial, dateKey string, sel Selection, commits []CommitRecord, recent []string) string {
	var b strings.Builder
	b.WriteString(ed.Voice + "\n\n")
	b.WriteString(ed.Structure + "\n\n")
	b.WriteString(ed.Redaction + "\n\n")
	for _, ex := range ed.Examples {
		fmt.Fprintf(&b, "## Style Example (%s)\n%s\n\n", ex.Name, ex.Content)
	}
	if len(recent) > 0 {
		b.WriteString("## Recent Published Titles\n")
		for _, t := range recent {
			b.WriteString("- " + t + "\n")
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "## Selected Angle for %s\n%s\n\n", dateKey, sel.Angle)
	b.WriteString("## Evidence From Main-Branch Commits\n\n")
	for _, c := range commits {
		if c.Visibility == "abstract" {
			fmt.Fprintf(&b, "### Commit %s — VISIBILITY: ABSTRACT (PRIVATE REPO: NEVER NAME REPO/ORG OR COPY PROPRIETARY CODE)\n", c.ShortSHA)
		} else {
			fmt.Fprintf(&b, "### Commit %s — VISIBILITY: PUBLIC (%s — %s)\n", c.ShortSHA, c.RepoFullName, c.URL)
		}
		fmt.Fprintf(&b, "Message:\n%s\n\n", c.Message)
		for _, doc := range c.OpenSpecDocs {
			fmt.Fprintf(&b, "OpenSpec Artifact (%s):\n%s\n\n", doc.Path, doc.Content)
		}
		for _, f := range c.Files {
			fmt.Fprintf(&b, "File: %s (%s +%d/-%d)\n", f.Filename, f.Status, f.Additions, f.Deletions)
			if f.Patch != "" {
				fmt.Fprintf(&b, "```diff\n%s\n```\n", f.Patch)
			}
		}
		b.WriteString("\n")
	}
	b.WriteString("Return ONLY valid JSON matching this schema:\n")
	b.WriteString(`{"title":"...","subtitle":"...","slug":"optional-lowercase-slug","body":"markdown body","tags":["tag1","tag2"],"repos":["only/public-repos"],"minutes":5}` + "\n")
	return b.String()
}

func buildRepairPrompt(redactionMD string, draft ArticleDraft, violations []string) string {
	rawDraft, _ := json.MarshalIndent(draft, "", "  ")
	var b strings.Builder
	b.WriteString("Your previous release-note JSON failed our automated redaction/quality gate.\n\n")
	b.WriteString("Violations to fix:\n")
	for _, v := range violations {
		b.WriteString("- " + v + "\n")
	}
	b.WriteString("\nPrivacy & Redaction Rules:\n" + redactionMD + "\n\n")
	b.WriteString("Previous JSON:\n" + string(rawDraft) + "\n\n")
	b.WriteString("Rewrite the JSON cleanly so ALL violations are eliminated while keeping the deep engineering lesson intact. Return ONLY valid JSON.\n")
	return b.String()
}

var secretLeakPatterns = []*regexp.Regexp{
	regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
	regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}`),
	regexp.MustCompile(`\b(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`\brgw_[A-Za-z0-9_-]{16,}`),
	regexp.MustCompile(`\bops_[A-Za-z0-9+/=_-]{20,}`),
	regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`),
	regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}`),
}

// CheckDraft deterministically validates quality and verifies zero private-repo
// names, excluded repo names, or secret tokens leaked into public output.
func CheckDraft(draft ArticleDraft, abstractTerms []string) []string {
	var errs []string
	if strings.TrimSpace(draft.Title) == "" {
		errs = append(errs, "missing title")
	}
	if len(strings.TrimSpace(draft.Body)) < 200 {
		errs = append(errs, "body too short (<200 chars)")
	}
	combined := strings.Join([]string{
		draft.Title,
		draft.Subtitle,
		draft.Slug,
		draft.Body,
		strings.Join(draft.Tags, " "),
		strings.Join(draft.Repos, " "),
	}, "\n")
	lower := strings.ToLower(combined)

	forbidden := append([]string{"american-dream-enterprises", "mono-repo"}, abstractTerms...)
	seen := map[string]bool{}
	for _, term := range forbidden {
		t := strings.ToLower(strings.TrimSpace(term))
		if len(t) < 3 || seen[t] {
			continue
		}
		seen[t] = true
		if containsIdentifier(lower, t) {
			errs = append(errs, fmt.Sprintf("private/excluded identifier leaked: %q", t))
		}
	}
	for _, re := range secretLeakPatterns {
		if re.MatchString(combined) {
			errs = append(errs, "secret/token pattern detected in output")
			break
		}
	}
	return errs
}

func containsIdentifier(haystack, needle string) bool {
	escaped := regexp.QuoteMeta(needle)
	re := regexp.MustCompile(`(^|[^a-z0-9_-])` + escaped + `([^a-z0-9_-]|$)`)
	return re.MatchString(haystack)
}

func sanitizePublicRepos(claimed []string, commits []CommitRecord) []string {
	allowed := map[string]string{}
	for _, c := range commits {
		if c.Visibility == "public" {
			allowed[strings.ToLower(c.RepoFullName)] = c.RepoFullName
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, r := range claimed {
		if canonical, ok := allowed[strings.ToLower(strings.TrimSpace(r))]; ok && !seen[canonical] {
			seen[canonical] = true
			out = append(out, canonical)
		}
	}
	return out
}

func filterCommits(all []CommitRecord, shas []string) []CommitRecord {
	if len(shas) == 0 {
		return nil
	}
	var out []CommitRecord
	for _, c := range all {
		for _, want := range shas {
			w := strings.ToLower(strings.TrimSpace(want))
			if w != "" && strings.HasPrefix(strings.ToLower(c.SHA), w) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

func shouldSkipCommit(msg string, patterns []string) bool {
	subj := firstLine(msg)
	for _, pat := range patterns {
		re, err := regexp.Compile(pat)
		if err != nil {
			continue
		}
		if re.MatchString(subj) {
			return true
		}
	}
	return false
}

func renderMarkdownArtifact(d ArticleDraft) string {
	var b strings.Builder
	b.WriteString("# " + d.Title + "\n\n")
	if d.Subtitle != "" {
		b.WriteString("_" + d.Subtitle + "_\n\n")
	}
	if len(d.Tags) > 0 {
		b.WriteString("Tags: " + strings.Join(d.Tags, ", ") + "\n")
	}
	if len(d.Repos) > 0 {
		b.WriteString("Repos: " + strings.Join(d.Repos, ", ") + "\n")
	}
	b.WriteString("\n---\n\n")
	b.WriteString(d.Body + "\n")
	return b.String()
}

func writeJSONArtifact(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

type runStatus struct {
	Running   bool   `json:"running"`
	Task      string `json:"task,omitempty"`
	StartedAt string `json:"started_at"`
}

func beginRunStatus(layout paths.Layout, task string) func() {
	path := filepath.Join(layout.StateDir(), "c3po", "status.json")
	writeStatus(path, runStatus{
		Running:   true,
		Task:      task,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
	})
	return func() {
		writeStatus(path, runStatus{})
	}
}

func writeStatus(path string, st runStatus) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	body, err := json.Marshal(st)
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(body, '\n'), 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}
