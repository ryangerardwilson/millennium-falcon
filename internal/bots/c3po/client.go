package c3po

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client calls the ryangerardwilson.com admin API. The token is never logged.
type Client struct {
	Origin string
	Token  string
	HTTP   *http.Client
}

type Release struct {
	ID           int64      `json:"id,omitempty"`
	Slug         string     `json:"slug,omitempty"`
	DateKey      string     `json:"date_key"`
	Stardate     string     `json:"stardate,omitempty"`
	Title        string     `json:"title"`
	Subtitle     string     `json:"subtitle"`
	Body         string     `json:"body"`
	Tags         []string   `json:"tags"`
	Repos        []string   `json:"repos"`
	Minutes      int        `json:"minutes,omitempty"`
	Status       string     `json:"status"`
	SourceDigest string     `json:"source_digest,omitempty"`
	PublishedAt  *time.Time `json:"published_at,omitempty"`
}

type Page struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Body  string `json:"body"`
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

type Landing struct {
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

type Key struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Prefix string `json:"prefix"`
	Token  string `json:"token,omitempty"`
}

type APIError struct {
	Status int
	Detail string
}

func (e *APIError) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("the site returned %d", e.Status)
	}
	return e.Detail
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 60 * time.Second}
}

func (c *Client) ListReleases() ([]Release, error) {
	var out []Release
	err := c.do(http.MethodGet, "/api/v1/releases", nil, &out)
	return out, err
}

func (c *Client) GetRelease(slug string) (Release, error) {
	var out Release
	err := c.do(http.MethodGet, "/api/v1/releases/"+slug, nil, &out)
	return out, err
}

func (c *Client) CreateRelease(in Release) (Release, error) {
	var out Release
	err := c.do(http.MethodPost, "/api/v1/releases", in, &out)
	return out, err
}

func (c *Client) UpdateRelease(slug string, in Release) (Release, error) {
	var out Release
	err := c.do(http.MethodPut, "/api/v1/releases/"+slug, in, &out)
	return out, err
}

func (c *Client) DeleteRelease(slug string) error {
	return c.do(http.MethodDelete, "/api/v1/releases/"+slug, nil, nil)
}

func (c *Client) GetLanding() (Landing, error) {
	var out Landing
	err := c.do(http.MethodGet, "/api/v1/landing", nil, &out)
	return out, err
}

func (c *Client) PutLanding(in Landing) (Landing, error) {
	if in.Socials == nil {
		in.Socials = []Social{}
	}
	if in.Crew == nil {
		in.Crew = []CrewMember{}
	}
	var out Landing
	err := c.do(http.MethodPut, "/api/v1/landing", in, &out)
	return out, err
}

func (c *Client) PutMedia(name string, raw []byte) (Landing, error) {
	var out Landing
	err := c.doRaw(http.MethodPut, "/api/v1/media/"+name, "application/octet-stream", raw, &out)
	return out, err
}

func (c *Client) ListPages() ([]Page, error) {
	var out []Page
	err := c.do(http.MethodGet, "/api/v1/pages", nil, &out)
	return out, err
}

func (c *Client) PutPage(slug string, in Page) (Page, error) {
	var out Page
	err := c.do(http.MethodPut, "/api/v1/pages/"+slug, in, &out)
	return out, err
}

func (c *Client) DeletePage(slug string) error {
	return c.do(http.MethodDelete, "/api/v1/pages/"+slug, nil, nil)
}

func (c *Client) ListKeys() ([]Key, error) {
	var out []Key
	err := c.do(http.MethodGet, "/api/v1/keys", nil, &out)
	return out, err
}

func (c *Client) CreateKey(name string) (Key, error) {
	var out Key
	err := c.do(http.MethodPost, "/api/v1/keys", map[string]string{"name": name}, &out)
	return out, err
}

func (c *Client) DeleteKey(id int64) error {
	return c.do(http.MethodDelete, fmt.Sprintf("/api/v1/keys/%d", id), nil, nil)
}

func (c *Client) do(method, path string, in, out any) error {
	var body []byte
	var err error
	if in != nil {
		body, err = json.Marshal(in)
		if err != nil {
			return err
		}
	}
	return c.doRaw(method, path, "application/json", body, out)
}

func (c *Client) doRaw(method, path, contentType string, body []byte, out any) error {
	origin := strings.TrimRight(strings.TrimSpace(c.Origin), "/")
	if origin == "" {
		return errors.New("c3po origin is empty")
	}
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, origin+path, reader)
	if err != nil {
		return err
	}
	if strings.TrimSpace(c.Token) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.Token))
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(raw, &apiErr)
		return &APIError{Status: resp.StatusCode, Detail: strings.TrimSpace(apiErr.Error)}
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}
