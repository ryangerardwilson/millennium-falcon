// Package domain owns the core types, normalization rules, and narrow
// persistence/media ports for the ryangerardwilson.com site (BD-1, BD-5, BD-8).
package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	// ErrNotFound reports a missing domain entity (replaces leaking gorm.ErrRecordNotFound).
	ErrNotFound = errors.New("not found")
	// ErrConflict reports a uniqueness conflict such as a duplicate release slug.
	ErrConflict = errors.New("conflict")
	// ErrValidation reports invalid input rejected at domain normalization.
	ErrValidation = errors.New("validation failed")
)

// ReleaseStatus enumerates allowed release publish states (TY-7).
type ReleaseStatus string

const (
	StatusDraft     ReleaseStatus = "draft"
	StatusPublished ReleaseStatus = "published"
)

// ParseReleaseStatus validates raw into a closed ReleaseStatus enum.
func ParseReleaseStatus(raw string) (ReleaseStatus, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", string(StatusPublished):
		return StatusPublished, nil
	case string(StatusDraft):
		return StatusDraft, nil
	default:
		return "", fmt.Errorf("%w: invalid status %q (want draft or published)", ErrValidation, raw)
	}
}

// MediaSlot enumerates allowed uploaded site image slots (TY-7).
type MediaSlot string

const (
	MediaPortrait MediaSlot = "portrait"
	MediaCover    MediaSlot = "cover"
)

// ParseMediaSlot validates name into a closed MediaSlot.
func ParseMediaSlot(name string) (MediaSlot, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case string(MediaPortrait):
		return MediaPortrait, nil
	case string(MediaCover):
		return MediaCover, nil
	default:
		return "", fmt.Errorf("%w: photo must be portrait or cover", ErrValidation)
	}
}

// Release is one daily engineering release note / ship's log transmission.
type Release struct {
	ID           int64
	Slug         string
	DateKey      string
	Stardate     string
	Title        string
	Subtitle     string
	Body         string
	Tags         []string
	Repos        []string
	Minutes      int
	Status       ReleaseStatus
	SourceDigest string
	PublishedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// ReleaseSummary is a lightweight projection for prev/next navigation (DA-8).
type ReleaseSummary struct {
	Slug    string
	DateKey string
	Title   string
}

// Page is a static Markdown page such as /about.
type Page struct {
	Slug      string
	Title     string
	Body      string
	UpdatedAt time.Time
}

type Social struct {
	Label string
	URL   string
}

type CrewMember struct {
	Code    string
	Role    string
	Summary string
}

// Landing holds editable landing-page copy and profile metadata.
type Landing struct {
	BrandFull       string
	BrandShort      string
	MetaTitle       string
	MetaDescription string
	Beacon          string
	Hero            string
	Lede            string
	AboutHeading    string
	AboutText       string
	FooterName      string
	Portrait        string
	Cover           string
	Socials         []Social
	Crew            []CrewMember
}

// APIKey is one stored admin API key record (Token is populated only on creation).
type APIKey struct {
	ID        int64
	Name      string
	Prefix    string
	Hash      string
	CreatedAt time.Time
	Token     string
}

// ReleaseFilter constrains release listings with bounded pagination (DA-9).
type ReleaseFilter struct {
	Status        ReleaseStatus
	OnlyPublished bool
	Now           time.Time
	Limit         int
	Offset        int
}

var (
	slugRe    = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	nonSlugRe = regexp.MustCompile(`[^a-z0-9]+`)
	dateKeyRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// CheckSlug validates a URL slug.
func CheckSlug(slug string) error {
	if len(slug) < 2 || len(slug) > 120 || !slugRe.MatchString(slug) {
		return fmt.Errorf("%w: slug must be lowercase letters, numbers, and hyphens", ErrValidation)
	}
	return nil
}

// Slugify converts free text into a URL-safe slug segment.
func Slugify(text string) string {
	s := strings.ToLower(strings.TrimSpace(text))
	s = nonSlugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 96 {
		s = strings.Trim(s[:96], "-")
	}
	return s
}

// MakeReleaseSlug constructs a default slug from dateKey and title.
func MakeReleaseSlug(dateKey, title string) string {
	base := Slugify(title)
	if base == "" {
		base = "transmission"
	}
	if dateKeyRe.MatchString(dateKey) {
		return dateKey + "-" + base
	}
	return base
}

// ReadingMinutes estimates reading duration clamped to [1, 119].
func ReadingMinutes(body string) int {
	words := len(strings.Fields(body))
	mins := (words + 219) / 220
	if mins < 1 {
		return 1
	}
	if mins > 119 {
		return 119
	}
	return mins
}

// NormalizeList trims and case-insensitively deduplicates string lists.
func NormalizeList(items []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, raw := range items {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		key := strings.ToLower(s)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, s)
	}
	return out
}

// JoinCSV serializes a normalized string list.
func JoinCSV(items []string) string {
	return strings.Join(NormalizeList(items), ",")
}

// SplitCSV parses a comma-separated string into a normalized list.
func SplitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return NormalizeList(strings.Split(raw, ","))
}

// NormalizeRelease validates and normalizes a Release using the injected clock (BD-8, AP-4).
func NormalizeRelease(in Release, now time.Time) (Release, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Subtitle = strings.TrimSpace(in.Subtitle)
	in.Body = strings.ReplaceAll(strings.TrimSpace(in.Body), "\r\n", "\n")
	in.SourceDigest = strings.TrimSpace(in.SourceDigest)
	if in.Title == "" {
		return Release{}, fmt.Errorf("%w: title is required", ErrValidation)
	}
	if in.Body == "" {
		return Release{}, fmt.Errorf("%w: body is required", ErrValidation)
	}
	in.DateKey = strings.TrimSpace(in.DateKey)
	if !dateKeyRe.MatchString(in.DateKey) {
		return Release{}, fmt.Errorf("%w: date_key must match YYYY-MM-DD", ErrValidation)
	}
	in.Slug = strings.TrimSpace(in.Slug)
	if in.Slug == "" {
		in.Slug = MakeReleaseSlug(in.DateKey, in.Title)
	}
	if err := CheckSlug(in.Slug); err != nil {
		return Release{}, err
	}
	if strings.TrimSpace(in.Stardate) == "" {
		in.Stardate = in.DateKey
	}
	in.Tags = NormalizeList(in.Tags)
	in.Repos = NormalizeList(in.Repos)
	if in.Minutes == 0 {
		in.Minutes = ReadingMinutes(in.Body)
	} else if in.Minutes < 1 || in.Minutes > 119 {
		return Release{}, fmt.Errorf("%w: minutes must be between 1 and 119", ErrValidation)
	}
	status, err := ParseReleaseStatus(string(in.Status))
	if err != nil {
		return Release{}, err
	}
	in.Status = status
	if in.Status == StatusPublished && in.PublishedAt == nil {
		ts := now.UTC()
		in.PublishedAt = &ts
	}
	return in, nil
}

// NormalizePage validates and normalizes a static Page (AP-4).
func NormalizePage(in Page) (Page, error) {
	in.Slug = strings.TrimSpace(in.Slug)
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.ReplaceAll(strings.TrimSpace(in.Body), "\r\n", "\n")
	if in.Slug == "home" || CheckSlug(in.Slug) != nil {
		return Page{}, fmt.Errorf("%w: page slug is not valid", ErrValidation)
	}
	if in.Title == "" {
		return Page{}, fmt.Errorf("%w: page title is required", ErrValidation)
	}
	if in.Body == "" {
		return Page{}, fmt.Errorf("%w: page body is required", ErrValidation)
	}
	return in, nil
}

// NormalizeLanding fills blank landing fields from defaults.
func NormalizeLanding(in Landing) Landing {
	def := DefaultLanding()
	if strings.TrimSpace(in.BrandFull) == "" {
		in.BrandFull = def.BrandFull
	}
	if strings.TrimSpace(in.BrandShort) == "" {
		in.BrandShort = def.BrandShort
	}
	if strings.TrimSpace(in.MetaTitle) == "" {
		in.MetaTitle = def.MetaTitle
	}
	if strings.TrimSpace(in.MetaDescription) == "" {
		in.MetaDescription = def.MetaDescription
	}
	if strings.TrimSpace(in.Beacon) == "" {
		in.Beacon = def.Beacon
	}
	if strings.TrimSpace(in.Hero) == "" {
		in.Hero = def.Hero
	}
	if strings.TrimSpace(in.Lede) == "" {
		in.Lede = def.Lede
	}
	if strings.TrimSpace(in.AboutHeading) == "" {
		in.AboutHeading = def.AboutHeading
	}
	if strings.TrimSpace(in.AboutText) == "" {
		in.AboutText = def.AboutText
	}
	if strings.TrimSpace(in.FooterName) == "" {
		in.FooterName = def.FooterName
	}
	if len(in.Socials) == 0 {
		in.Socials = def.Socials
	}
	if len(in.Crew) == 0 {
		in.Crew = def.Crew
	}
	return in
}

// ParseLandingJSON decodes persisted landing JSON and normalizes missing fields.
func ParseLandingJSON(raw string) Landing {
	var wire struct {
		BrandFull       string `json:"brand_full"`
		BrandShort      string `json:"brand_short"`
		MetaTitle       string `json:"meta_title"`
		MetaDescription string `json:"meta_description"`
		Beacon          string `json:"beacon"`
		Hero            string `json:"hero"`
		Lede            string `json:"lede"`
		AboutHeading    string `json:"about_heading"`
		AboutText       string `json:"about_text"`
		FooterName      string `json:"footer_name"`
		Portrait        string `json:"portrait"`
		Cover           string `json:"cover"`
		Socials         []struct {
			Label string `json:"label"`
			URL   string `json:"url"`
		} `json:"socials"`
		Crew []struct {
			Code    string `json:"code"`
			Role    string `json:"role"`
			Summary string `json:"summary"`
		} `json:"crew"`
	}
	_ = json.Unmarshal([]byte(raw), &wire)
	out := Landing{
		BrandFull:       wire.BrandFull,
		BrandShort:      wire.BrandShort,
		MetaTitle:       wire.MetaTitle,
		MetaDescription: wire.MetaDescription,
		Beacon:          wire.Beacon,
		Hero:            wire.Hero,
		Lede:            wire.Lede,
		AboutHeading:    wire.AboutHeading,
		AboutText:       wire.AboutText,
		FooterName:      wire.FooterName,
		Portrait:        wire.Portrait,
		Cover:           wire.Cover,
	}
	for _, s := range wire.Socials {
		out.Socials = append(out.Socials, Social{Label: s.Label, URL: s.URL})
	}
	for _, c := range wire.Crew {
		out.Crew = append(out.Crew, CrewMember{Code: c.Code, Role: c.Role, Summary: c.Summary})
	}
	return NormalizeLanding(out)
}

// MarshalLandingJSON serializes a Landing value for storage.
func MarshalLandingJSON(in Landing) (string, error) {
	type wireSocial struct {
		Label string `json:"label"`
		URL   string `json:"url"`
	}
	type wireCrew struct {
		Code    string `json:"code"`
		Role    string `json:"role"`
		Summary string `json:"summary"`
	}
	wire := struct {
		BrandFull       string       `json:"brand_full"`
		BrandShort      string       `json:"brand_short"`
		MetaTitle       string       `json:"meta_title"`
		MetaDescription string       `json:"meta_description"`
		Beacon          string       `json:"beacon"`
		Hero            string       `json:"hero"`
		Lede            string       `json:"lede"`
		AboutHeading    string       `json:"about_heading"`
		AboutText       string       `json:"about_text"`
		FooterName      string       `json:"footer_name"`
		Portrait        string       `json:"portrait"`
		Cover           string       `json:"cover"`
		Socials         []wireSocial `json:"socials"`
		Crew            []wireCrew   `json:"crew"`
	}{
		BrandFull:       in.BrandFull,
		BrandShort:      in.BrandShort,
		MetaTitle:       in.MetaTitle,
		MetaDescription: in.MetaDescription,
		Beacon:          in.Beacon,
		Hero:            in.Hero,
		Lede:            in.Lede,
		AboutHeading:    in.AboutHeading,
		AboutText:       in.AboutText,
		FooterName:      in.FooterName,
		Portrait:        in.Portrait,
		Cover:           in.Cover,
		Socials:         make([]wireSocial, 0, len(in.Socials)),
		Crew:            make([]wireCrew, 0, len(in.Crew)),
	}
	for _, s := range in.Socials {
		wire.Socials = append(wire.Socials, wireSocial{Label: s.Label, URL: s.URL})
	}
	for _, c := range in.Crew {
		wire.Crew = append(wire.Crew, wireCrew{Code: c.Code, Role: c.Role, Summary: c.Summary})
	}
	raw, err := json.Marshal(wire)
	return string(raw), err
}

// Excerpt returns the first plain paragraph line from Markdown body, capped at 180 chars.
func Excerpt(body string) string {
	for _, line := range strings.Split(body, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") || strings.HasPrefix(s, "```") || strings.HasPrefix(s, ">") || strings.HasPrefix(s, "- ") {
			continue
		}
		if len(s) > 180 {
			return s[:177] + "..."
		}
		return s
	}
	return ""
}

// HashKey returns the lowercase SHA-256 hex digest of an API token.
func HashKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// NewAPIKey generates a cryptographically random rgw_ bearer token.
func NewAPIKey() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "rgw_" + base64.RawURLEncoding.EncodeToString(buf), nil
}

// DefaultLanding returns fallback site copy when no landing record is stored yet.
func DefaultLanding() Landing {
	return Landing{
		BrandFull:       "RYAN GERARD WILSON",
		BrandShort:      "SOFTWARE & AI SYSTEMS",
		MetaTitle:       "Ryan Gerard Wilson — Engineering Notes",
		MetaDescription: "I shepherd coding agents from Millennium Falcon, my open-source Linux workstation—turning specs, guardrails, and daily commits into clean, durable software.",
		Beacon:          "DAILY ENGINEERING RELEASE NOTES",
		Hero:            "Growing codebases with agents, not churning them from a factory.",
		Lede:            "Every morning at 05:00 IST, an automated publishing pipeline studies the real code and design specs I pushed to main over the last 24 hours and writes one deep dive into the problem solved and the design behind it.",
		AboutHeading:    "About Me",
		AboutText:       "I shepherd coding agents from Millennium Falcon, my open-source Linux workstation—turning specs, guardrails, and daily commits into clean, durable software.",
		FooterName:      "Ryan Gerard Wilson",
		Portrait:        "/media/portrait.jpg",
		Socials: []Social{
			{Label: "GitHub", URL: "https://github.com/ryangerardwilson"},
			{Label: "X", URL: "https://x.com/ryan_improvises"},
			{Label: "LinkedIn", URL: "https://www.linkedin.com/in/ryangerardwilson"},
		},
		Crew: []CrewMember{
			{Code: "PUBLISHER", Role: "Turns daily git diffs and design specs into plain-English release notes", Summary: "Reads commits pushed to main every morning, selects the most useful engineering lesson, and publishes a focused technical deep dive."},
			{Code: "CODE GUARD", Role: "AST boundaries, complexity gates, and hash-checked edits for agents", Summary: "Prevents coding agents from silently overwriting files, tangling dependencies, or inflating function complexity."},
			{Code: "SANDBOX", Role: "Isolates coding agents inside Linux Landlock sandboxes", Summary: "Confines agent sessions to explicit workspace paths and brokers writes with deterministic verification."},
			{Code: "MEMORY", Role: "Consolidates cross-agent session learnings into searchable notes", Summary: "Captures hard-won debugging context across coding sessions so agents start with institutional memory."},
			{Code: "WORKSPACE", Role: "Custom Linux desktop, tmux session manager, and keyboard-first setup", Summary: "Runs multiple coding agents side by side with live session telemetry and instant workspace switching."},
		},
	}
}

// DefaultAboutPage returns fallback /about content when no page row exists yet.
func DefaultAboutPage() Page {
	return Page{
		Slug:  "about",
		Title: "About Me",
		Body: `I am a software and machine learning engineer shepherding coding agents from [Millennium Falcon](https://github.com/ryangerardwilson/millennium-falcon), my open-source Linux workstation built around keyboard-first tooling and multi-agent workflows.

Most agent-generated software looks like it rolled off a factory floor: verbose, inconsistent, duplicated state, and quietly eroding boundaries. I spend my time on the opposite craft — **shepherding coding agents to grow clean, durable codebases with taste**.

## How I build with coding agents

- **Design specs before code**: Written proposals and design docs make intent explicit before any agent writes a line.
- **Executable guardrails**: Automated AST hooks, cyclomatic complexity limits, single-owner state, and architecture tests keep agents honest across long sessions.
- **Sandboxed execution**: Coding agents run inside strict Linux Landlock sandboxes with audited writes and shared cross-session memory.
- **Daily release notes**: Every morning at 05:00 IST, an automated pipeline studies what actually shipped to main over the past 24 hours and publishes one honest engineering breakdown here.

Private work repositories are always abstracted into general engineering lessons — never leaking proprietary code or internal names. Open-source projects under [github.com/ryangerardwilson](https://github.com/ryangerardwilson) are shared openly.`,
	}
}
