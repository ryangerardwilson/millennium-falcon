package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	statusDraft     = "draft"
	statusPublished = "published"
)

// Release is one daily engineering release note / ship's log transmission.
type Release struct {
	ID           int64      `json:"id"`
	Slug         string     `json:"slug"`
	DateKey      string     `json:"date_key"`
	Stardate     string     `json:"stardate"`
	Title        string     `json:"title"`
	Subtitle     string     `json:"subtitle"`
	Body         string     `json:"body"`
	Tags         []string   `json:"tags"`
	Repos        []string   `json:"repos"`
	Minutes      int        `json:"minutes"`
	Status       string     `json:"status"`
	SourceDigest string     `json:"source_digest,omitempty"`
	PublishedAt  *time.Time `json:"published_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Page is a static Markdown page such as /about.
type Page struct {
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Social struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type CrewMember struct {
	Code    string `json:"code"`
	Role    string `json:"role"`
	Summary string `json:"summary"`
}

// Home holds the editable landing-page copy and captain profile.
type Home struct {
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
	Socials         []Social     `json:"socials"`
	Crew            []CrewMember `json:"crew"`
}

var (
	slugRe    = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	nonSlugRe = regexp.MustCompile(`[^a-z0-9]+`)
	mediaName = regexp.MustCompile(`^[a-z0-9-]+\.jpg$`)
	dateKeyRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

func checkSlug(slug string) error {
	if len(slug) < 2 || len(slug) > 120 || !slugRe.MatchString(slug) {
		return errors.New("slug must be lowercase letters, numbers, and hyphens")
	}
	return nil
}

func slugify(text string) string {
	s := strings.ToLower(strings.TrimSpace(text))
	s = nonSlugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 96 {
		s = strings.TrimRight(s[:96], "-")
	}
	return s
}

func makeReleaseSlug(dateKey, title string) string {
	base := slugify(title)
	if base == "" {
		base = "transmission"
	}
	if dateKeyRe.MatchString(dateKey) && !strings.HasPrefix(base, dateKey+"-") {
		return dateKey + "-" + base
	}
	return base
}

func makeStardate(dateKey string) string {
	if dateKeyRe.MatchString(dateKey) {
		return "LOG " + strings.ReplaceAll(dateKey, "-", ".")
	}
	return "LOG " + time.Now().UTC().Format("2006.01.02")
}

func readingMinutes(body string) int {
	words := len(strings.Fields(body))
	mins := (words + 199) / 200
	if mins < 1 {
		return 1
	}
	if mins > 119 {
		return 119
	}
	return mins
}

func normalizeList(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, raw := range items {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		key := strings.ToLower(v)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, v)
	}
	return out
}

func joinCSV(items []string) string {
	return strings.Join(normalizeList(items), ",")
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return normalizeList(strings.Split(raw, ","))
}

func normalizeRelease(in Release) (Release, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Subtitle = strings.TrimSpace(in.Subtitle)
	in.Body = strings.ReplaceAll(strings.TrimSpace(in.Body), "\r\n", "\n")
	in.SourceDigest = strings.TrimSpace(in.SourceDigest)
	if in.Title == "" {
		return Release{}, errors.New("title is required")
	}
	if in.Body == "" {
		return Release{}, errors.New("body is required")
	}
	in.DateKey = strings.TrimSpace(in.DateKey)
	if !dateKeyRe.MatchString(in.DateKey) {
		if in.PublishedAt != nil {
			in.DateKey = in.PublishedAt.UTC().Format("2006-01-02")
		} else {
			in.DateKey = time.Now().UTC().Format("2006-01-02")
		}
	}
	in.Slug = strings.TrimSpace(in.Slug)
	if in.Slug == "" {
		in.Slug = makeReleaseSlug(in.DateKey, in.Title)
	}
	if err := checkSlug(in.Slug); err != nil {
		return Release{}, err
	}
	if strings.TrimSpace(in.Stardate) == "" {
		in.Stardate = makeStardate(in.DateKey)
	}
	in.Tags = normalizeList(in.Tags)
	in.Repos = normalizeList(in.Repos)
	if in.Minutes < 1 || in.Minutes > 119 {
		in.Minutes = readingMinutes(in.Body)
	}
	switch strings.ToLower(strings.TrimSpace(in.Status)) {
	case "", statusPublished:
		in.Status = statusPublished
		if in.PublishedAt == nil {
			now := time.Now().UTC()
			in.PublishedAt = &now
		}
	case statusDraft:
		in.Status = statusDraft
	default:
		return Release{}, fmt.Errorf("invalid status %q (want draft or published)", in.Status)
	}
	return in, nil
}

func normalizePage(in Page) (Page, error) {
	in.Slug = strings.TrimSpace(in.Slug)
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.ReplaceAll(strings.TrimSpace(in.Body), "\r\n", "\n")
	if in.Slug == "home" || checkSlug(in.Slug) != nil {
		return Page{}, errors.New("page slug is not valid")
	}
	if in.Title == "" {
		return Page{}, errors.New("page title is required")
	}
	return in, nil
}

func normalizeHome(in Home) (Home, error) {
	def := seedHome()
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
	return in, nil
}

func parseHomeJSON(raw string) Home {
	var h Home
	_ = json.Unmarshal([]byte(raw), &h)
	norm, _ := normalizeHome(h)
	return norm
}

func excerpt(body string) string {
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

func randomToken() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
