package domain

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Store is the persistence port defined by the domain layer (BD-2, DA-4).
type Store interface {
	Ping(ctx context.Context) error
	LoadLanding(ctx context.Context) (Landing, error)
	SaveLanding(ctx context.Context, landing Landing, now time.Time) error
	ListPages(ctx context.Context, limit, offset int) ([]Page, error)
	LoadPage(ctx context.Context, slug string) (Page, error)
	SavePage(ctx context.Context, page Page, now time.Time) (Page, error)
	DeletePage(ctx context.Context, slug string) error
	ListReleases(ctx context.Context, filter ReleaseFilter) ([]Release, error)
	LoadRelease(ctx context.Context, slug string) (Release, error)
	NeighborReleases(ctx context.Context, slug string, now time.Time) (prev, next *ReleaseSummary, err error)
	CreateRelease(ctx context.Context, in Release, now time.Time) (Release, bool, error)
	UpdateRelease(ctx context.Context, slug string, in Release, now time.Time) (Release, error)
	DeleteRelease(ctx context.Context, slug string) error
	KeyExists(ctx context.Context, hash string) (bool, error)
	ListKeys(ctx context.Context, limit, offset int) ([]APIKey, error)
	CreateKey(ctx context.Context, name, prefix, hash string, now time.Time) (APIKey, error)
	DeleteKey(ctx context.Context, id int64) error
	ResetAll(ctx context.Context) error
}

// MediaWriter persists validated site images and returns their public URL path.
type MediaWriter interface {
	WritePhoto(slot MediaSlot, raw []byte) (string, error)
	DeletePhoto(urlPath string) error
}

// Service implements site domain workflows decoupled from HTTP and ORM details (BD-5, BD-6).
type Service struct {
	Store Store
	Media MediaWriter
	Now   func() time.Time
}

func (s *Service) clock() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) Ping(ctx context.Context) error {
	return s.Store.Ping(ctx)
}

func (s *Service) AuthorizeToken(ctx context.Context, token string) bool {
	tok := strings.TrimSpace(token)
	if !strings.HasPrefix(tok, "rgw_") {
		return false
	}
	ok, err := s.Store.KeyExists(ctx, HashKey(tok))
	return err == nil && ok
}

func (s *Service) GetLanding(ctx context.Context) (Landing, error) {
	landing, err := s.Store.LoadLanding(ctx)
	if errors.Is(err, ErrNotFound) {
		return DefaultLanding(), nil
	}
	return landing, err
}

func (s *Service) SaveLanding(ctx context.Context, in Landing) (Landing, error) {
	norm := NormalizeLanding(in)
	if err := s.Store.SaveLanding(ctx, norm, s.clock()); err != nil {
		return Landing{}, err
	}
	return norm, nil
}

// UploadMedia writes the validated image and updates landing metadata, cleaning up
// the written file if persistence fails (BD-6, SO-6).
func (s *Service) UploadMedia(ctx context.Context, rawSlot string, raw []byte) (Landing, error) {
	slot, err := ParseMediaSlot(rawSlot)
	if err != nil {
		return Landing{}, err
	}
	if s.Media == nil {
		return Landing{}, errors.New("media storage unavailable")
	}
	path, err := s.Media.WritePhoto(slot, raw)
	if err != nil {
		return Landing{}, fmt.Errorf("%w: %s", ErrValidation, err.Error())
	}
	landing, err := s.GetLanding(ctx)
	if err != nil {
		_ = s.Media.DeletePhoto(path)
		return Landing{}, err
	}
	if slot == MediaPortrait {
		landing.Portrait = path
	} else {
		landing.Cover = path
	}
	if err := s.Store.SaveLanding(ctx, landing, s.clock()); err != nil {
		_ = s.Media.DeletePhoto(path)
		return Landing{}, err
	}
	return landing, nil
}

func (s *Service) ListReleases(ctx context.Context, status string, onlyPublished bool, limit, offset int) ([]Release, error) {
	filter := ReleaseFilter{
		OnlyPublished: onlyPublished,
		Now:           s.clock(),
		Limit:         limit,
		Offset:        offset,
	}
	if status != "" {
		st, err := ParseReleaseStatus(status)
		if err != nil {
			return nil, err
		}
		filter.Status = st
	}
	return s.Store.ListReleases(ctx, filter)
}

func (s *Service) GetRelease(ctx context.Context, slug string) (Release, error) {
	return s.Store.LoadRelease(ctx, slug)
}

func (s *Service) NeighborReleases(ctx context.Context, slug string) (*ReleaseSummary, *ReleaseSummary, error) {
	return s.Store.NeighborReleases(ctx, slug, s.clock())
}

func (s *Service) CreateRelease(ctx context.Context, in Release) (Release, bool, error) {
	now := s.clock()
	norm, err := NormalizeRelease(in, now)
	if err != nil {
		return Release{}, false, err
	}
	return s.Store.CreateRelease(ctx, norm, now)
}

func (s *Service) UpdateRelease(ctx context.Context, slug string, in Release) (Release, error) {
	now := s.clock()
	if strings.TrimSpace(in.Slug) == "" {
		in.Slug = slug
	}
	norm, err := NormalizeRelease(in, now)
	if err != nil {
		return Release{}, err
	}
	return s.Store.UpdateRelease(ctx, slug, norm, now)
}

func (s *Service) DeleteRelease(ctx context.Context, slug string) error {
	return s.Store.DeleteRelease(ctx, slug)
}

func (s *Service) ListPages(ctx context.Context, limit, offset int) ([]Page, error) {
	return s.Store.ListPages(ctx, limit, offset)
}

func (s *Service) GetPage(ctx context.Context, slug string) (Page, error) {
	return s.Store.LoadPage(ctx, slug)
}

func (s *Service) SavePage(ctx context.Context, slug string, in Page) (Page, error) {
	in.Slug = slug
	norm, err := NormalizePage(in)
	if err != nil {
		return Page{}, err
	}
	return s.Store.SavePage(ctx, norm, s.clock())
}

func (s *Service) DeletePage(ctx context.Context, slug string) error {
	if strings.TrimSpace(slug) == "home" {
		return ErrNotFound
	}
	return s.Store.DeletePage(ctx, slug)
}

func (s *Service) ListKeys(ctx context.Context, limit, offset int) ([]APIKey, error) {
	return s.Store.ListKeys(ctx, limit, offset)
}

func (s *Service) CreateKey(ctx context.Context, name string) (APIKey, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return APIKey{}, fmt.Errorf("%w: name is required", ErrValidation)
	}
	tok, err := NewAPIKey()
	if err != nil {
		return APIKey{}, err
	}
	return s.CreateFixedKey(ctx, name, tok)
}

// CreateFixedKey stores a specific API key token (used by local deterministic seeding).
func (s *Service) CreateFixedKey(ctx context.Context, name, token string) (APIKey, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return APIKey{}, fmt.Errorf("%w: name is required", ErrValidation)
	}
	if !strings.HasPrefix(token, "rgw_") || len(token) < 12 {
		return APIKey{}, fmt.Errorf("%w: token must start with rgw_ and be at least 12 chars", ErrValidation)
	}
	created, err := s.Store.CreateKey(ctx, name, token[:12], HashKey(token), s.clock())
	if err != nil {
		return APIKey{}, err
	}
	created.Token = token
	return created, nil
}

func (s *Service) DeleteKey(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: invalid key id", ErrValidation)
	}
	return s.Store.DeleteKey(ctx, id)
}
