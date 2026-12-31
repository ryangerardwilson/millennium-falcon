// Package seed provides deterministic, synthetic, idempotent seed and reset
// routines routed through domain.Service and gated to local/test environments
// only (LD-4..LD-12).
package seed

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"ryangerardwilson.com/site/internal/domain"
)

// LocalDevAPIKey is the known synthetic bearer token seeded in local/test
// environments and documented in docs/local-development.md (LD-5, LD-11).
const LocalDevAPIKey = "rgw_local_dev_00000000000000000000000000000000"

// CheckLocalEnvironment refuses seed/reset against any non-local or production
// database or public origin (LD-9).
func CheckLocalEnvironment(databaseURL, origin, appEnv string) error {
	env := strings.ToLower(strings.TrimSpace(appEnv))
	if env == "prod" || env == "production" || env == "staging" {
		return fmt.Errorf("refusing to seed/reset in %q environment", appEnv)
	}
	if !isLoopbackOrigin(origin) {
		return fmt.Errorf("refusing to seed/reset non-local origin %q", origin)
	}
	if !isLocalDatabaseURL(databaseURL) {
		return fmt.Errorf("refusing to seed/reset non-local DATABASE_URL")
	}
	return nil
}

func isLoopbackOrigin(origin string) bool {
	if strings.TrimSpace(origin) == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "127.0.0.1" || host == "localhost" || host == "::1"
}

func isLocalDatabaseURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		qHost := strings.ToLower(u.Query().Get("host"))
		return strings.HasPrefix(qHost, "/run/") || strings.HasPrefix(qHost, "/tmp/") || strings.HasPrefix(qHost, "/var/run/") || qHost == "localhost" || qHost == "127.0.0.1"
	}
	return host == "127.0.0.1" || host == "localhost" || host == "::1" || host == "postgres" || host == "db"
}

// SyntheticLanding returns deterministic synthetic landing copy (LD-5).
func SyntheticLanding() domain.Landing {
	return domain.Landing{
		BrandFull:       "EXAMPLE ENGINEER",
		BrandShort:      "SYSTEMS & AGENT CRAFT",
		MetaTitle:       "Example Engineer — Local Dev Notes",
		MetaDescription: "Synthetic local development dataset for the engineering release-notes site.",
		Beacon:          "LOCAL DEV ENGINEERING NOTES",
		Hero:            "Growing codebases with specs, guardrails, and tests.",
		Lede:            "Deterministic synthetic notes covering published, draft, short, and long entries.",
		AboutHeading:    "About This Sandbox",
		AboutText:       "Synthetic local profile used exclusively for local development and automated tests.",
		FooterName:      "Example Engineer",
		Portrait:        "/media/portrait.jpg",
		Socials: []domain.Social{
			{Label: "GitHub", URL: "https://example.com/github"},
			{Label: "RSS", URL: "http://127.0.0.1:8080/rss.xml"},
		},
		Crew: []domain.CrewMember{
			{Code: "PUBLISHER", Role: "Automated release-notes publisher", Summary: "Synthetic pipeline role."},
			{Code: "GUARD", Role: "AST & complexity gate", Summary: "Synthetic code guard role."},
		},
	}
}

// SyntheticPages returns synthetic static pages (LD-5, LD-7).
func SyntheticPages() []domain.Page {
	return []domain.Page{
		{
			Slug:  "about",
			Title: "About Local Sandbox",
			Body:  "This is synthetic local development copy. Never seed production identity or credentials here.",
		},
		{
			Slug:  "colophon",
			Title: "Colophon",
			Body:  "Rendered with Go html/template and strict monochrome CSS tokens.",
		},
	}
}

// SyntheticReleases returns deterministic releases relative to now covering every
// status (published, draft) and boundary (minutes 1 & 119, empty subtitle, multi-tag) (LD-7, LD-10, LD-12).
func SyntheticReleases(now time.Time) []domain.Release {
	base := now.UTC().Truncate(24 * time.Hour)
	day0 := base.Format("2006-01-02")
	day1 := base.AddDate(0, 0, -1).Format("2006-01-02")
	day2 := base.AddDate(0, 0, -2).Format("2006-01-02")
	t0 := base.Add(5 * time.Hour)
	t1 := base.AddDate(0, 0, -1).Add(5 * time.Hour)

	return []domain.Release{
		{
			Slug:         "local-published-architecture",
			DateKey:      day0,
			Title:        "Enforcing Single-Source OpenAPI Contracts",
			Subtitle:     "How generated DTOs eliminate server-client drift.",
			Body:         "## The Tension\n\nHand-written specs drift quietly. Code generation keeps every endpoint honest.",
			Tags:         []string{"architecture", "openapi", "go"},
			Repos:        []string{"example/millennium-falcon"},
			Minutes:      4,
			Status:       domain.StatusPublished,
			SourceDigest: "seed-digest-published-1",
			PublishedAt:  &t0,
		},
		{
			Slug:         "local-published-min-boundary",
			DateKey:      day1,
			Title:        "One-Minute Boundary Check",
			Subtitle:     "",
			Body:         "Short published note exercising empty subtitle and minimum reading time.",
			Tags:         []string{"testing"},
			Repos:        []string{"example/sandbox"},
			Minutes:      1,
			Status:       domain.StatusPublished,
			SourceDigest: "seed-digest-published-2",
			PublishedAt:  &t1,
		},
		{
			Slug:         "local-draft-deep-dive",
			DateKey:      day2,
			Title:        "Unpublished Draft Deep Dive",
			Subtitle:     "Exercises draft filtering and maximum reading-time boundary.",
			Body:         "## Draft Notes\n\nThis draft must stay hidden on public routes and appear only to authenticated admin API callers.",
			Tags:         []string{"draft", "persistence"},
			Repos:        []string{"example/sandbox"},
			Minutes:      119,
			Status:       domain.StatusDraft,
			SourceDigest: "seed-digest-draft-1",
		},
	}
}

// Seed populates synthetic local data idempotently through domain.Service write paths (LD-4, LD-6, LD-7).
func Seed(ctx context.Context, svc *domain.Service, now time.Time) error {
	if _, err := svc.SaveLanding(ctx, SyntheticLanding()); err != nil {
		return err
	}
	for _, p := range SyntheticPages() {
		if _, err := svc.SavePage(ctx, p.Slug, p); err != nil {
			return err
		}
	}
	for _, rel := range SyntheticReleases(now) {
		if _, _, err := svc.CreateRelease(ctx, rel); err != nil && !errors.Is(err, domain.ErrConflict) {
			return err
		}
	}
	if !svc.AuthorizeToken(ctx, LocalDevAPIKey) {
		if _, err := svc.CreateFixedKey(ctx, "local-dev", LocalDevAPIKey); err != nil && !errors.Is(err, domain.ErrConflict) {
			return err
		}
	}
	return nil
}

// Reset clears local data and re-applies the deterministic synthetic seed set (LD-4).
func Reset(ctx context.Context, svc *domain.Service, now time.Time) error {
	if err := svc.Store.ResetAll(ctx); err != nil {
		return err
	}
	return Seed(ctx, svc, now)
}
