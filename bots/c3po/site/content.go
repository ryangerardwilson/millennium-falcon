package main

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const adminEmail = "ryan@wilsonfamilyoffice.in"

var (
	slugRe    = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	mediaName = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*\.(?:jpg|png|webp)$`)
)

type Quote struct {
	Quote string `json:"quote"`
	Name  string `json:"name"`
	Work  string `json:"work"`
}

type Social struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type Resource struct {
	Heading string `json:"heading"`
	Title   string `json:"title"`
	Sub     string `json:"sub"`
	CTA     string `json:"cta"`
	Href    string `json:"href"`
}

type Home struct {
	BrandFull       string   `json:"brand_full"`
	BrandShort      string   `json:"brand_short"`
	MetaTitle       string   `json:"meta_title"`
	MetaDescription string   `json:"meta_description"`
	Hero            string   `json:"hero"`
	Lede            string   `json:"lede"`
	Praise          string   `json:"praise"`
	Quotes          []Quote  `json:"quotes"`
	Resource        Resource `json:"resource"`
	AboutHeading    string   `json:"about_heading"`
	AboutText       string   `json:"about_text"`
	CTATitle        string   `json:"cta_title"`
	CTALede         string   `json:"cta_lede"`
	CTAFine         string   `json:"cta_fine"`
	FooterName      string   `json:"footer_name"`
	Portrait        string   `json:"portrait"`
	Cover           string   `json:"cover"`
	Socials         []Social `json:"socials"`
}

type Post struct {
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	PublishedAt *time.Time `json:"published_at"`
	Minutes     int        `json:"minutes"`
	Popular     bool       `json:"popular"`
	New         bool       `json:"-"`
}

type Page struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func checkSlug(slug string) error {
	if len(slug) > 80 || !slugRe.MatchString(slug) {
		return errors.New("slug must be lowercase words separated by hyphens")
	}
	return nil
}

func requireLen(name, value string, max int) error {
	if strings.TrimSpace(value) == "" || len(value) > max {
		return fmt.Errorf("%s must be 1 to %d characters", name, max)
	}
	return nil
}

func optionalLen(name, value string, max int) error {
	if len(value) > max {
		return fmt.Errorf("%s must be at most %d characters", name, max)
	}
	return nil
}

func checkHTTPS(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return errors.New("links must start with https://")
	}
	return nil
}

func checkHref(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" || (strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//")) {
		return nil
	}
	return checkHTTPS(raw)
}

func safeMedia(raw string) string {
	raw = strings.TrimSpace(raw)
	if i := strings.IndexAny(raw, "?#"); i >= 0 {
		raw = raw[:i]
	}
	name := strings.TrimPrefix(raw, "/media/")
	if name == raw || !mediaName.MatchString(name) {
		return ""
	}
	return "/media/" + name
}

func normalizeHome(h Home) (Home, error) {
	h = trimHome(h)
	fields := []struct {
		name  string
		value string
		max   int
	}{
		{"wordmark", h.BrandFull, 80},
		{"short wordmark", h.BrandShort, 20},
		{"title", h.MetaTitle, 120},
		{"hero", h.Hero, 280},
		{"lede", h.Lede, 400},
		{"about heading", h.AboutHeading, 80},
		{"about text", h.AboutText, 800},
		{"newsletter title", h.CTATitle, 160},
		{"footer name", h.FooterName, 80},
	}
	for _, field := range fields {
		if err := requireLen(field.name, field.value, field.max); err != nil {
			return Home{}, err
		}
	}
	optional := []struct {
		name  string
		value string
		max   int
	}{
		{"description", h.MetaDescription, 300},
		{"praise", h.Praise, 160},
		{"newsletter lede", h.CTALede, 200},
		{"fine print", h.CTAFine, 120},
		{"resource heading", h.Resource.Heading, 40},
		{"resource title", h.Resource.Title, 160},
		{"resource subtitle", h.Resource.Sub, 160},
		{"resource button", h.Resource.CTA, 80},
	}
	for _, field := range optional {
		if err := optionalLen(field.name, field.value, field.max); err != nil {
			return Home{}, err
		}
	}
	if err := checkHref(h.Resource.Href); err != nil {
		return Home{}, err
	}
	quotes, err := cleanQuotes(h.Quotes)
	if err != nil {
		return Home{}, err
	}
	socials, err := cleanSocials(h.Socials)
	if err != nil {
		return Home{}, err
	}
	h.Quotes = quotes
	h.Socials = socials
	h.Portrait = safeMedia(h.Portrait)
	h.Cover = safeMedia(h.Cover)
	return h, nil
}

func trimHome(h Home) Home {
	h.BrandFull = strings.TrimSpace(h.BrandFull)
	h.BrandShort = strings.TrimSpace(h.BrandShort)
	h.MetaTitle = strings.TrimSpace(h.MetaTitle)
	h.MetaDescription = strings.TrimSpace(h.MetaDescription)
	h.Hero = strings.TrimSpace(h.Hero)
	h.Lede = strings.TrimSpace(h.Lede)
	h.Praise = strings.TrimSpace(h.Praise)
	h.AboutHeading = strings.TrimSpace(h.AboutHeading)
	h.AboutText = strings.TrimSpace(h.AboutText)
	h.CTATitle = strings.TrimSpace(h.CTATitle)
	h.CTALede = strings.TrimSpace(h.CTALede)
	h.CTAFine = strings.TrimSpace(h.CTAFine)
	h.FooterName = strings.TrimSpace(h.FooterName)
	h.Resource.Heading = strings.TrimSpace(h.Resource.Heading)
	h.Resource.Title = strings.TrimSpace(h.Resource.Title)
	h.Resource.Sub = strings.TrimSpace(h.Resource.Sub)
	h.Resource.CTA = strings.TrimSpace(h.Resource.CTA)
	h.Resource.Href = strings.TrimSpace(h.Resource.Href)
	return h
}

func cleanQuotes(in []Quote) ([]Quote, error) {
	if len(in) > 8 {
		return nil, errors.New("keep eight quotes or fewer")
	}
	var out []Quote
	for _, quote := range in {
		quote.Quote = strings.TrimSpace(quote.Quote)
		quote.Name = strings.TrimSpace(quote.Name)
		quote.Work = strings.TrimSpace(quote.Work)
		if quote.Quote == "" {
			continue
		}
		if err := requireLen("quote", quote.Quote, 400); err != nil {
			return nil, err
		}
		if err := optionalLen("quote name", quote.Name, 80); err != nil {
			return nil, err
		}
		if err := optionalLen("quote work", quote.Work, 80); err != nil {
			return nil, err
		}
		out = append(out, quote)
	}
	return out, nil
}

func cleanSocials(in []Social) ([]Social, error) {
	if len(in) > 6 {
		return nil, errors.New("keep six social links or fewer")
	}
	var out []Social
	for _, social := range in {
		social.Label = strings.TrimSpace(social.Label)
		social.URL = strings.TrimSpace(social.URL)
		if social.Label == "" && social.URL == "" {
			continue
		}
		if err := requireLen("social label", social.Label, 40); err != nil {
			return nil, err
		}
		if err := checkHTTPS(social.URL); err != nil || social.URL == "" {
			return nil, errors.New("social links must start with https://")
		}
		out = append(out, social)
	}
	return out, nil
}

// checkEssayText trims and checks the words of an essay.
func checkEssayText(title, body string) (string, string, error) {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if err := requireLen("title", title, 160); err != nil {
		return "", "", err
	}
	if strings.ContainsAny(title, "\r\n") {
		return "", "", errors.New("the title must be one line")
	}
	if body == "" {
		return "", "", errors.New("the essay needs a body")
	}
	if len(body) > 100000 {
		return "", "", errors.New("essay body is too long")
	}
	return title, body, nil
}

// normalizePost needs a slug and a publish time from the queue. It never picks a time itself.
func normalizePost(p Post) (Post, error) {
	p.Slug = strings.TrimSpace(p.Slug)
	if err := checkSlug(p.Slug); err != nil {
		return Post{}, err
	}
	title, body, err := checkEssayText(p.Title, p.Body)
	if err != nil {
		return Post{}, err
	}
	if p.PublishedAt == nil || p.PublishedAt.IsZero() {
		return Post{}, errors.New("the essay needs a publish time")
	}
	at := p.PublishedAt.UTC()
	p.Title, p.Body, p.PublishedAt = title, body, &at
	p.Minutes = readingMinutes(body)
	return p, nil
}

func normalizePage(p Page) (Page, error) {
	p.Slug = strings.TrimSpace(p.Slug)
	p.Title = strings.TrimSpace(p.Title)
	p.Body = strings.TrimSpace(p.Body)
	if err := checkSlug(p.Slug); err != nil {
		return Page{}, err
	}
	if p.Slug == "home" {
		return Page{}, errors.New("the landing page is edited on its own screen")
	}
	if err := requireLen("title", p.Title, 160); err != nil {
		return Page{}, err
	}
	if len(p.Body) > 100000 {
		return Page{}, errors.New("page body is too long")
	}
	return p, nil
}

func isGuide(slug string) bool {
	switch slug {
	case "home", "about", "privacy", "fulfillment":
		return false
	default:
		return true
	}
}

func isNew(at *time.Time, now time.Time) bool {
	if at == nil || at.After(now) {
		return false
	}
	return now.Sub(*at) <= 8*24*time.Hour
}

func checkEmail(raw string) error {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if len(raw) < 3 || len(raw) > 200 || !strings.Contains(raw, "@") || strings.ContainsAny(raw, " \t\r\n") {
		return errors.New("email is not valid")
	}
	return nil
}

func padQuotes(in []Quote) []Quote {
	out := append([]Quote{}, in...)
	for len(out) < 6 {
		out = append(out, Quote{})
	}
	return out[:6]
}

func padSocials(in []Social) []Social {
	out := append([]Social{}, in...)
	for len(out) < 4 {
		out = append(out, Social{})
	}
	return out[:4]
}
