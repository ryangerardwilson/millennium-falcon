package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"ryangerardwilson.com/site/internal/contract"
	"ryangerardwilson.com/site/internal/domain"
	"ryangerardwilson.com/site/internal/httpapi"
	"ryangerardwilson.com/site/internal/seed"
)

type memStore struct {
	pingErr  error
	hasHome  bool
	landing  domain.Landing
	pages    map[string]domain.Page
	releases map[string]domain.Release
	keys     map[int64]domain.APIKey
	nextID   int64
}

func newMemStore() *memStore {
	return &memStore{
		pages:    map[string]domain.Page{},
		releases: map[string]domain.Release{},
		keys:     map[int64]domain.APIKey{},
		nextID:   1,
	}
}

func (m *memStore) Ping(context.Context) error { return m.pingErr }

func (m *memStore) LoadLanding(context.Context) (domain.Landing, error) {
	if !m.hasHome {
		return domain.Landing{}, domain.ErrNotFound
	}
	return m.landing, nil
}

func (m *memStore) SaveLanding(_ context.Context, l domain.Landing, _ time.Time) error {
	m.hasHome = true
	m.landing = l
	return nil
}

func (m *memStore) ListPages(_ context.Context, limit, offset int) ([]domain.Page, error) {
	var out []domain.Page
	for _, p := range m.pages {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return sliceBounds(out, limit, offset), nil
}

func (m *memStore) LoadPage(_ context.Context, slug string) (domain.Page, error) {
	p, ok := m.pages[slug]
	if !ok {
		return domain.Page{}, domain.ErrNotFound
	}
	return p, nil
}

func (m *memStore) SavePage(_ context.Context, p domain.Page, now time.Time) (domain.Page, error) {
	p.UpdatedAt = now.UTC()
	m.pages[p.Slug] = p
	return p, nil
}

func (m *memStore) DeletePage(_ context.Context, slug string) error {
	if _, ok := m.pages[slug]; !ok {
		return domain.ErrNotFound
	}
	delete(m.pages, slug)
	return nil
}

func (m *memStore) ListReleases(_ context.Context, f domain.ReleaseFilter) ([]domain.Release, error) {
	var out []domain.Release
	for _, r := range m.releases {
		if f.OnlyPublished && r.Status != domain.StatusPublished {
			continue
		}
		if f.Status != "" && r.Status != f.Status {
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].DateKey != out[j].DateKey {
			return out[i].DateKey > out[j].DateKey
		}
		return out[i].ID > out[j].ID
	})
	return sliceBounds(out, f.Limit, f.Offset), nil
}

func (m *memStore) LoadRelease(_ context.Context, slug string) (domain.Release, error) {
	r, ok := m.releases[slug]
	if !ok {
		return domain.Release{}, domain.ErrNotFound
	}
	return r, nil
}

func (m *memStore) NeighborReleases(ctx context.Context, slug string, now time.Time) (*domain.ReleaseSummary, *domain.ReleaseSummary, error) {
	all, _ := m.ListReleases(ctx, domain.ReleaseFilter{OnlyPublished: true, Now: now})
	for i, r := range all {
		if r.Slug != slug {
			continue
		}
		var prev, next *domain.ReleaseSummary
		if i > 0 {
			n := domain.ReleaseSummary{Slug: all[i-1].Slug, DateKey: all[i-1].DateKey, Title: all[i-1].Title}
			next = &n
		}
		if i+1 < len(all) {
			p := domain.ReleaseSummary{Slug: all[i+1].Slug, DateKey: all[i+1].DateKey, Title: all[i+1].Title}
			prev = &p
		}
		return prev, next, nil
	}
	return nil, nil, nil
}

func (m *memStore) CreateRelease(_ context.Context, in domain.Release, now time.Time) (domain.Release, bool, error) {
	if in.SourceDigest != "" {
		for _, r := range m.releases {
			if r.SourceDigest == in.SourceDigest {
				return r, false, nil
			}
		}
	}
	if _, exists := m.releases[in.Slug]; exists {
		return domain.Release{}, false, domain.ErrConflict
	}
	in.ID = m.nextID
	m.nextID++
	in.CreatedAt = now.UTC()
	in.UpdatedAt = now.UTC()
	m.releases[in.Slug] = in
	return in, true, nil
}

func (m *memStore) UpdateRelease(_ context.Context, slug string, in domain.Release, now time.Time) (domain.Release, error) {
	old, ok := m.releases[slug]
	if !ok {
		return domain.Release{}, domain.ErrNotFound
	}
	in.ID = old.ID
	in.CreatedAt = old.CreatedAt
	in.UpdatedAt = now.UTC()
	delete(m.releases, slug)
	m.releases[in.Slug] = in
	return in, nil
}

func (m *memStore) DeleteRelease(_ context.Context, slug string) error {
	if _, ok := m.releases[slug]; !ok {
		return domain.ErrNotFound
	}
	delete(m.releases, slug)
	return nil
}

func (m *memStore) KeyExists(_ context.Context, hash string) (bool, error) {
	for _, k := range m.keys {
		if k.Hash == hash {
			return true, nil
		}
	}
	return false, nil
}

func (m *memStore) ListKeys(_ context.Context, limit, offset int) ([]domain.APIKey, error) {
	var out []domain.APIKey
	for _, k := range m.keys {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return sliceBounds(out, limit, offset), nil
}

func (m *memStore) CreateKey(_ context.Context, name, prefix, hash string, now time.Time) (domain.APIKey, error) {
	k := domain.APIKey{ID: m.nextID, Name: name, Prefix: prefix, Hash: hash, CreatedAt: now.UTC()}
	m.nextID++
	m.keys[k.ID] = k
	return k, nil
}

func (m *memStore) DeleteKey(_ context.Context, id int64) error {
	if _, ok := m.keys[id]; !ok {
		return domain.ErrNotFound
	}
	delete(m.keys, id)
	return nil
}

func (m *memStore) ResetAll(context.Context) error {
	m.hasHome = false
	m.pages = map[string]domain.Page{}
	m.releases = map[string]domain.Release{}
	m.keys = map[int64]domain.APIKey{}
	return nil
}

func sliceBounds[T any](items []T, limit, offset int) []T {
	if offset >= len(items) {
		return []T{}
	}
	items = items[offset:]
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items
}

func newTestHandler(t *testing.T) (http.Handler, *memStore, *domain.Service) {
	t.Helper()
	fixedNow := time.Date(2026, 12, 27, 5, 0, 0, 0, time.UTC)
	st := newMemStore()
	svc := &domain.Service{Store: st, Now: func() time.Time { return fixedNow }}
	if err := seed.Seed(context.Background(), svc, fixedNow); err != nil {
		t.Fatalf("seed.Seed: %v", err)
	}
	srv, err := httpapi.New(svc, httpapi.Config{Origin: "http://127.0.0.1:8080"}, httpapi.Assets{
		TemplatesHTML: `{{define "page-home"}}home{{end}}{{define "page-logs"}}logs{{end}}{{define "page-log"}}log{{end}}{{define "page-about"}}about{{end}}`,
		AssetPath:     func(n string) string { return "/static/" + n },
		Markdown:      func(s string) template.HTML { return template.HTML(s) },
	})
	if err != nil {
		t.Fatalf("httpapi.New: %v", err)
	}
	return srv.Routes(), st, svc
}

func doReq(h http.Handler, method, target, token string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAPIAuthAndContractValidation(t *testing.T) {
	h, _, _ := newTestHandler(t)

	// Unauthenticated request returns 401 with canonical Error JSON shape (AP-5).
	unauth := doReq(h, http.MethodGet, "/api/v1/releases", "", nil)
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauth status = %d, want 401", unauth.Code)
	}
	var apiErr contract.Error
	if err := json.Unmarshal(unauth.Body.Bytes(), &apiErr); err != nil || apiErr.Error == "" {
		t.Fatalf("expected canonical JSON Error, got %q", unauth.Body.String())
	}

	// Unknown JSON field rejected by strict OpenAPI boundary decoder (AP-4).
	unknownField := doReq(h, http.MethodPost, "/api/v1/keys", seed.LocalDevAPIKey, []byte(`{"name":"bot","bogus":true}`))
	if unknownField.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status = %d, want 400 (%s)", unknownField.Code, unknownField.Body.String())
	}

	// Invalid ?status query rejected (AP-4).
	badStatus := doReq(h, http.MethodGet, "/api/v1/releases?status=archived", seed.LocalDevAPIKey, nil)
	if badStatus.Code != http.StatusBadRequest {
		t.Fatalf("invalid status query = %d, want 400", badStatus.Code)
	}

	// Invalid date_key rejected rather than silently defaulted (AP-4).
	badDate := doReq(h, http.MethodPost, "/api/v1/releases", seed.LocalDevAPIKey,
		[]byte(`{"date_key":"not-a-date","title":"T","body":"B","status":"published"}`))
	if badDate.Code != http.StatusBadRequest {
		t.Fatalf("invalid date_key = %d, want 400", badDate.Code)
	}

	// Empty page body rejected (AP-4).
	emptyBody := doReq(h, http.MethodPut, "/api/v1/pages/notes", seed.LocalDevAPIKey,
		[]byte(`{"slug":"notes","title":"Notes","body":""}`))
	if emptyBody.Code != http.StatusBadRequest {
		t.Fatalf("empty page body = %d, want 400", emptyBody.Code)
	}
}

func TestAPIDeleteReturns204And404WhenMissing(t *testing.T) {
	h, _, _ := newTestHandler(t)

	// Delete existing release -> 204 No Content, then 404 on second delete (AP-2, AP-10).
	delRel := doReq(h, http.MethodDelete, "/api/v1/releases/local-draft-deep-dive", seed.LocalDevAPIKey, nil)
	if delRel.Code != http.StatusNoContent || delRel.Body.Len() != 0 {
		t.Fatalf("delete release = %d %q, want 204 empty", delRel.Code, delRel.Body.String())
	}
	delRelAgain := doReq(h, http.MethodDelete, "/api/v1/releases/local-draft-deep-dive", seed.LocalDevAPIKey, nil)
	if delRelAgain.Code != http.StatusNotFound {
		t.Fatalf("delete missing release = %d, want 404", delRelAgain.Code)
	}

	// Delete existing page -> 204, missing page -> 404 (AP-10).
	delPage := doReq(h, http.MethodDelete, "/api/v1/pages/colophon", seed.LocalDevAPIKey, nil)
	if delPage.Code != http.StatusNoContent {
		t.Fatalf("delete page = %d, want 204", delPage.Code)
	}
	delPageMissing := doReq(h, http.MethodDelete, "/api/v1/pages/colophon", seed.LocalDevAPIKey, nil)
	if delPageMissing.Code != http.StatusNotFound {
		t.Fatalf("delete missing page = %d, want 404", delPageMissing.Code)
	}

	// Create + revoke key -> 201, 204, then 404 (AP-10).
	createdRec := doReq(h, http.MethodPost, "/api/v1/keys", seed.LocalDevAPIKey, []byte(`{"name":"temp"}`))
	if createdRec.Code != http.StatusCreated {
		t.Fatalf("create key = %d %s", createdRec.Code, createdRec.Body.String())
	}
	var created contract.Key
	if err := json.Unmarshal(createdRec.Body.Bytes(), &created); err != nil || created.ID == 0 || !strings.HasPrefix(created.Token, "rgw_") {
		t.Fatalf("unexpected key response: %+v", created)
	}
	delKey := doReq(h, http.MethodDelete, "/api/v1/keys/999999", seed.LocalDevAPIKey, nil)
	if delKey.Code != http.StatusNotFound {
		t.Fatalf("delete missing key = %d, want 404", delKey.Code)
	}
}

func TestPublicHealthAndSearchJSONConformToOpenAPI(t *testing.T) {
	h, _, _ := newTestHandler(t)

	health := doReq(h, http.MethodGet, "/healthz", "", nil)
	if health.Code != http.StatusOK {
		t.Fatalf("healthz = %d", health.Code)
	}
	var hs contract.HealthStatus
	if err := json.Unmarshal(health.Body.Bytes(), &hs); err != nil || hs.Status != "ok" {
		t.Fatalf("healthz payload = %q", health.Body.String())
	}

	search := doReq(h, http.MethodGet, "/search.json", "", nil)
	if search.Code != http.StatusOK {
		t.Fatalf("search.json = %d", search.Code)
	}
	var entries []contract.SearchEntry
	if err := json.Unmarshal(search.Body.Bytes(), &entries); err != nil || len(entries) != 2 {
		t.Fatalf("search.json expected 2 published seeded entries, got %d (%s)", len(entries), search.Body.String())
	}
}

func TestSeedLocalGuardAndIdempotency(t *testing.T) {
	if err := seed.CheckLocalEnvironment("postgres://user:pass@prod.db.internal:5432/site", "http://127.0.0.1:8080", "local"); err == nil {
		t.Fatal("expected CheckLocalEnvironment to reject remote DATABASE_URL")
	}
	if err := seed.CheckLocalEnvironment("postgres://127.0.0.1:5432/rgw_local", "https://ryangerardwilson.com", "local"); err == nil {
		t.Fatal("expected CheckLocalEnvironment to reject production origin")
	}
	if err := seed.CheckLocalEnvironment("postgres://127.0.0.1:5432/rgw_local", "http://127.0.0.1:8080", "production"); err == nil {
		t.Fatal("expected CheckLocalEnvironment to reject production APP_ENV")
	}
	if err := seed.CheckLocalEnvironment("postgres:///rgw_local?host=/run/postgresql&sslmode=disable", "http://127.0.0.1:8080", "local"); err != nil {
		t.Fatalf("local unix socket DB rejected: %v", err)
	}

	// Idempotent double-seed produces identical counts (LD-4).
	_, st, svc := newTestHandler(t)
	fixedNow := time.Date(2026, 12, 27, 5, 0, 0, 0, time.UTC)
	if err := seed.Seed(context.Background(), svc, fixedNow); err != nil {
		t.Fatalf("second seed failed: %v", err)
	}
	if len(st.releases) != 3 || len(st.pages) != 2 || len(st.keys) != 1 {
		t.Fatalf("double seed duplicated rows: releases=%d pages=%d keys=%d", len(st.releases), len(st.pages), len(st.keys))
	}
}

func TestAllOpenAPIRoutesAreRegistered(t *testing.T) {
	h, _, _ := newTestHandler(t)
	for _, route := range contract.Routes {
		path := strings.NewReplacer("{name}", "portrait", "{slug}", "about", "{id}", "999").Replace(route.Path)
		rec := doReq(h, route.Method, path, "", nil)
		if rec.Code == http.StatusMethodNotAllowed {
			t.Errorf("OpenAPI route %s %s (%s) returned 405 Method Not Allowed", route.Method, route.Path, route.OperationID)
		}
		if !route.Public && rec.Code != http.StatusUnauthorized {
			t.Errorf("protected route %s %s (%s) returned %d without auth, want 401", route.Method, route.Path, route.OperationID, rec.Code)
		}
	}
}
