package release

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"

	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
)

const (
	defaultGitHubAPI  = "https://api.github.com"
	maxCommitsPerRun  = 24
	maxFilesPerCommit = 18
	maxPatchBytes     = 3500
	maxSpecBytes      = 8000
	maxRepoPages      = 5
)

// TokenResolver fetches a GitHub PAT from vault + item (e.g. nebula crypt).
type TokenResolver func(vault, item string) (string, error)

// Dossier is the complete harvested record for one lookback window.
type Dossier struct {
	DateKey       string          `json:"date_key"`
	Since         time.Time       `json:"since"`
	Until         time.Time       `json:"until"`
	SourceDigest  string          `json:"source_digest"`
	Commits       []CommitRecord  `json:"commits"`
	AbstractTerms []string        `json:"abstract_terms,omitempty"`
	Warnings      []string        `json:"warnings,omitempty"`
}

// CommitRecord captures one qualifying main-branch commit with bounded diffs
// and any touched OpenSpec documents.
type CommitRecord struct {
	Source       string        `json:"source"`
	RepoFullName string        `json:"repo_full_name"`
	RepoOwner    string        `json:"repo_owner"`
	RepoName     string        `json:"repo_name"`
	Private      bool          `json:"private"`
	Visibility   string        `json:"visibility"` // "public" or "abstract"
	Branch       string        `json:"branch"`
	SHA          string        `json:"sha"`
	ShortSHA     string        `json:"short_sha"`
	URL          string        `json:"url"`
	Message      string        `json:"message"`
	Subject      string        `json:"subject"`
	Author       string        `json:"author"`
	CommittedAt  time.Time     `json:"committed_at"`
	Additions    int           `json:"additions"`
	Deletions    int           `json:"deletions"`
	Files        []FileDiff    `json:"files"`
	OpenSpecDocs []OpenSpecDoc `json:"openspec_docs,omitempty"`
}

// FileDiff holds one bounded file change in a commit.
type FileDiff struct {
	Filename  string `json:"filename"`
	Status    string `json:"status"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Patch     string `json:"patch,omitempty"`
}

// OpenSpecDoc holds one touched OpenSpec markdown artifact fetched at commit SHA.
type OpenSpecDoc struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Harvester fetches main-branch commits, diffs, and OpenSpec docs from GitHub.
type Harvester struct {
	BaseURL string
	HTTP    *http.Client
	Tokens  TokenResolver
}

// Harvest collects qualifying commits across all configured GitHub sources.
func (h *Harvester) Harvest(ctx context.Context, cfg coreconfig.C3POReleaseNotesConfig, dateKey string, since, until time.Time) (Dossier, error) {
	eff := cfg.Effective()
	dos := Dossier{
		DateKey: dateKey,
		Since:   since.UTC(),
		Until:   until.UTC(),
	}
	seenCommit := map[string]bool{}
	abstractTerms := map[string]bool{}
	publicOwners := map[string]bool{}

	for _, src := range eff.Sources {
		if err := h.harvestSource(ctx, eff, src, since, until, &dos, seenCommit, abstractTerms, publicOwners); err != nil {
			dos.Warnings = append(dos.Warnings, fmt.Sprintf("source %s: %v", src.Name, err))
		}
	}

	sort.Slice(dos.Commits, func(i, j int) bool {
		return dos.Commits[i].CommittedAt.After(dos.Commits[j].CommittedAt)
	})
	if len(dos.Commits) > maxCommitsPerRun {
		dos.Commits = dos.Commits[:maxCommitsPerRun]
	}

	for owner := range publicOwners {
		delete(abstractTerms, strings.ToLower(owner))
	}
	for term := range abstractTerms {
		dos.AbstractTerms = append(dos.AbstractTerms, term)
	}
	sort.Strings(dos.AbstractTerms)
	dos.SourceDigest = computeDigest(dateKey, dos.Commits)
	return dos, nil
}

func (h *Harvester) harvestSource(
	ctx context.Context,
	eff coreconfig.C3POReleaseNotesConfig,
	src coreconfig.C3POGitHubSource,
	since, until time.Time,
	dos *Dossier,
	seenCommit map[string]bool,
	abstractTerms map[string]bool,
	publicOwners map[string]bool,
) error {
	if h.Tokens == nil {
		return fmt.Errorf("token resolver is nil")
	}
	token, err := h.Tokens(src.TokenVault, src.TokenItem)
	if err != nil {
		return fmt.Errorf("resolve token %s/%s: %w", src.TokenVault, src.TokenItem, err)
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("empty token %s/%s", src.TokenVault, src.TokenItem)
	}
	ownerSet := map[string]bool{}
	for _, o := range src.Owners {
		if trimmed := strings.ToLower(strings.TrimSpace(o)); trimmed != "" {
			ownerSet[trimmed] = true
		}
	}
	repos, err := h.listRepos(ctx, token, ownerSet, src.Exclude, since)
	if err != nil {
		return err
	}
	for _, repo := range repos {
		if len(dos.Commits) >= maxCommitsPerRun {
			break
		}
		vis := resolveVisibility(src.Visibility, repo.Private)
		if vis == "abstract" {
			abstractTerms[strings.ToLower(repo.FullName)] = true
			abstractTerms[strings.ToLower(repo.Name)] = true
			abstractTerms[strings.ToLower(repo.Owner.Login)] = true
		} else {
			publicOwners[strings.ToLower(repo.Owner.Login)] = true
		}
		commits, cerr := h.listRepoCommits(ctx, token, repo, src.Branch, since, until)
		if cerr != nil {
			dos.Warnings = append(dos.Warnings, fmt.Sprintf("%s: %v", repo.FullName, cerr))
			continue
		}
		for _, c := range commits {
			if seenCommit[c.SHA] || shouldSkipCommit(c.Commit.Message, eff.SkipCommitPatterns) {
				continue
			}
			rec, derr := h.fetchCommitDetail(ctx, token, src, repo, vis, c.SHA, eff.OpenSpecEnabled())
			if derr != nil {
				dos.Warnings = append(dos.Warnings, fmt.Sprintf("%s@%s: %v", repo.FullName, shortSHA(c.SHA), derr))
				continue
			}
			seenCommit[c.SHA] = true
			dos.Commits = append(dos.Commits, rec)
		}
	}
	return nil
}

type ghRepo struct {
	Name          string    `json:"name"`
	FullName      string    `json:"full_name"`
	Private       bool      `json:"private"`
	Archived      bool      `json:"archived"`
	DefaultBranch string    `json:"default_branch"`
	PushedAt      time.Time `json:"pushed_at"`
	Owner         struct {
		Login string `json:"login"`
	} `json:"owner"`
}

func (h *Harvester) listRepos(ctx context.Context, token string, owners map[string]bool, excludes []string, since time.Time) ([]ghRepo, error) {
	cutoff := since.Add(-1 * time.Hour)
	var out []ghRepo
	seen := map[string]bool{}
	for page := 1; page <= maxRepoPages; page++ {
		endpoint := fmt.Sprintf("/user/repos?affiliation=owner,collaborator,organization_member&sort=pushed&direction=desc&per_page=100&page=%d", page)
		var batch []ghRepo
		status, err := h.getJSON(ctx, token, endpoint, &batch)
		if err != nil {
			return nil, fmt.Errorf("list repos (status %d): %w", status, err)
		}
		if len(batch) == 0 {
			break
		}
		olderThanCutoff := false
		for _, r := range batch {
			if !r.PushedAt.IsZero() && r.PushedAt.Before(cutoff) {
				olderThanCutoff = true
				continue
			}
			if r.Archived || seen[strings.ToLower(r.FullName)] {
				continue
			}
			if len(owners) > 0 && !owners[strings.ToLower(r.Owner.Login)] {
				continue
			}
			if isExcludedRepo(r.FullName, excludes) {
				continue
			}
			seen[strings.ToLower(r.FullName)] = true
			out = append(out, r)
		}
		if olderThanCutoff || len(batch) < 100 {
			break
		}
	}
	return out, nil
}

type ghCommitItem struct {
	SHA     string `json:"sha"`
	HTMLURL string `json:"html_url"`
	Commit  struct {
		Message string `json:"message"`
		Author  struct {
			Name string    `json:"name"`
			Date time.Time `json:"date"`
		} `json:"author"`
		Committer struct {
			Date time.Time `json:"date"`
		} `json:"committer"`
	} `json:"commit"`
}

func (h *Harvester) listRepoCommits(ctx context.Context, token string, repo ghRepo, branch string, since, until time.Time) ([]ghCommitItem, error) {
	q := url.Values{}
	q.Set("sha", branch)
	q.Set("since", since.UTC().Format(time.RFC3339))
	q.Set("until", until.UTC().Format(time.RFC3339))
	q.Set("per_page", "50")
	endpoint := fmt.Sprintf("/repos/%s/commits?%s", repo.FullName, q.Encode())
	var items []ghCommitItem
	status, err := h.getJSON(ctx, token, endpoint, &items)
	if err != nil {
		if status == http.StatusNotFound || status == http.StatusConflict {
			return nil, nil // repo has no main branch or is empty
		}
		return nil, err
	}
	return items, nil
}

type ghCommitDetail struct {
	SHA     string `json:"sha"`
	HTMLURL string `json:"html_url"`
	Commit  struct {
		Message string `json:"message"`
		Author  struct {
			Name string    `json:"name"`
			Date time.Time `json:"date"`
		} `json:"author"`
		Committer struct {
			Date time.Time `json:"date"`
		} `json:"committer"`
	} `json:"commit"`
	Stats struct {
		Additions int `json:"additions"`
		Deletions int `json:"deletions"`
	} `json:"stats"`
	Files []struct {
		Filename  string `json:"filename"`
		Status    string `json:"status"`
		Additions int    `json:"additions"`
		Deletions int    `json:"deletions"`
		Patch     string `json:"patch"`
	} `json:"files"`
}

func (h *Harvester) fetchCommitDetail(
	ctx context.Context,
	token string,
	src coreconfig.C3POGitHubSource,
	repo ghRepo,
	vis, sha string,
	fetchOpenSpec bool,
) (CommitRecord, error) {
	var detail ghCommitDetail
	status, err := h.getJSON(ctx, token, fmt.Sprintf("/repos/%s/commits/%s", repo.FullName, sha), &detail)
	if err != nil {
		return CommitRecord{}, fmt.Errorf("commit detail (status %d): %w", status, err)
	}
	committed := detail.Commit.Committer.Date
	if committed.IsZero() {
		committed = detail.Commit.Author.Date
	}
	rec := CommitRecord{
		Source:       src.Name,
		RepoFullName: repo.FullName,
		RepoOwner:    repo.Owner.Login,
		RepoName:     repo.Name,
		Private:      repo.Private,
		Visibility:   vis,
		Branch:       src.Branch,
		SHA:          detail.SHA,
		ShortSHA:     shortSHA(detail.SHA),
		URL:          detail.HTMLURL,
		Message:      strings.TrimSpace(detail.Commit.Message),
		Subject:      firstLine(detail.Commit.Message),
		Author:       detail.Commit.Author.Name,
		CommittedAt:  committed.UTC(),
		Additions:    detail.Stats.Additions,
		Deletions:    detail.Stats.Deletions,
	}
	for _, f := range detail.Files {
		if isNoisyFile(f.Filename) {
			continue
		}
		if len(rec.Files) < maxFilesPerCommit {
			rec.Files = append(rec.Files, FileDiff{
				Filename:  f.Filename,
				Status:    f.Status,
				Additions: f.Additions,
				Deletions: f.Deletions,
				Patch:     truncateText(f.Patch, maxPatchBytes),
			})
		}
		if fetchOpenSpec && isOpenSpecFile(f.Filename) && f.Status != "removed" {
			if body, ok := h.fetchFileContent(ctx, token, repo.FullName, f.Filename, detail.SHA); ok {
				rec.OpenSpecDocs = append(rec.OpenSpecDocs, OpenSpecDoc{
					Path:    f.Filename,
					Content: truncateText(body, maxSpecBytes),
				})
			}
		}
	}
	return rec, nil
}

type ghContentResp struct {
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}

func (h *Harvester) fetchFileContent(ctx context.Context, token, fullName, filePath, ref string) (string, bool) {
	escaped := escapeRepoPath(filePath)
	endpoint := fmt.Sprintf("/repos/%s/contents/%s?ref=%s", fullName, escaped, url.QueryEscape(ref))
	var resp ghContentResp
	if _, err := h.getJSON(ctx, token, endpoint, &resp); err != nil {
		return "", false
	}
	if resp.Encoding != "base64" || resp.Content == "" {
		return "", false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(resp.Content, "\n", ""))
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(raw)), true
}

func (h *Harvester) getJSON(ctx context.Context, token, endpoint string, dst any) (int, error) {
	base := strings.TrimRight(h.BaseURL, "/")
	if base == "" {
		base = defaultGitHubAPI
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+endpoint, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", "mf-c3po-release-notes")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := h.HTTP
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("github HTTP %d: %s", resp.StatusCode, truncateText(strings.TrimSpace(string(body)), 240))
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return resp.StatusCode, err
	}
	return resp.StatusCode, nil
}

func resolveVisibility(sourceRule string, isPrivate bool) string {
	switch strings.ToLower(strings.TrimSpace(sourceRule)) {
	case "abstract":
		return "abstract"
	case "public":
		if isPrivate {
			return "abstract" // private repos are ALWAYS abstracted
		}
		return "public"
	default:
		if isPrivate {
			return "abstract"
		}
		return "public"
	}
}

func isExcludedRepo(fullName string, excludes []string) bool {
	lower := strings.ToLower(strings.TrimSpace(fullName))
	// Belt-and-suspenders permanent exclusion for ADE mono-repo.
	if strings.Contains(lower, "american-dream-enterprises") || strings.HasSuffix(lower, "/mono-repo") {
		return true
	}
	for _, pat := range excludes {
		p := strings.ToLower(strings.TrimSpace(pat))
		if p == "" {
			continue
		}
		if matched, err := path.Match(p, lower); err == nil && matched {
			return true
		}
		if lower == p {
			return true
		}
	}
	return false
}

func isNoisyFile(filename string) bool {
	base := strings.ToLower(path.Base(filename))
	switch base {
	case "go.sum", "package-lock.json", "pnpm-lock.yaml", "yarn.lock", "bun.lockb", "cargo.lock", "poetry.lock":
		return true
	}
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".pdf", ".zip", ".gz", ".woff", ".woff2", ".min.js", ".min.css"} {
		if strings.HasSuffix(base, ext) {
			return true
		}
	}
	return false
}

func isOpenSpecFile(filename string) bool {
	lower := strings.ToLower(strings.TrimPrefix(filename, "/"))
	return strings.HasPrefix(lower, "openspec/") && strings.HasSuffix(lower, ".md")
}

func escapeRepoPath(p string) string {
	parts := strings.Split(p, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func computeDigest(dateKey string, commits []CommitRecord) string {
	shas := make([]string, 0, len(commits))
	for _, c := range commits {
		shas = append(shas, c.RepoFullName+"@"+c.SHA)
	}
	sort.Strings(shas)
	h := sha256.Sum256([]byte(dateKey + "\n" + strings.Join(shas, "\n")))
	return hex.EncodeToString(h[:])
}

func shortSHA(sha string) string {
	if len(sha) > 8 {
		return sha[:8]
	}
	return sha
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		return strings.TrimSpace(s[:idx])
	}
	return s
}

func truncateText(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n... [truncated]"
}
