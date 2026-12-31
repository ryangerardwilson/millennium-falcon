// Package repo implements domain.Store on PostgreSQL via GORM using typed
// clause builders (DA-1..DA-5, DA-8..DA-10, DM-7).
package repo

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"

	"ryangerardwilson.com/site/internal/domain"
)

const defaultListLimit = 200

type schemaMigrationRow struct {
	Version   string    `gorm:"primaryKey"`
	AppliedAt time.Time `gorm:"type:timestamptz;not null"`
}

func (schemaMigrationRow) TableName() string { return "schema_migrations" }

type settingRow struct {
	Key   string `gorm:"primaryKey"`
	Value string `gorm:"not null"`
}

func (settingRow) TableName() string { return "settings" }

type pageRow struct {
	Slug      string    `gorm:"primaryKey"`
	Title     string    `gorm:"not null"`
	Body      string    `gorm:"not null"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;default:now();autoUpdateTime:false"`
}

func (pageRow) TableName() string { return "pages" }

type releaseRow struct {
	ID           int64      `gorm:"primaryKey;autoIncrement"`
	Slug         string     `gorm:"not null;uniqueIndex:releases_slug_key"`
	DateKey      string     `gorm:"not null;default:'';index:releases_date_key"`
	Stardate     string     `gorm:"not null;default:''"`
	Title        string     `gorm:"not null"`
	Subtitle     string     `gorm:"not null;default:''"`
	Body         string     `gorm:"not null;default:''"`
	Tags         string     `gorm:"not null;default:''"`
	Repos        string     `gorm:"not null;default:''"`
	Minutes      int        `gorm:"type:integer;not null;default:4;check:releases_minutes_check,minutes >= 1 AND minutes <= 119"`
	Status       string     `gorm:"type:text;not null;default:'published';check:releases_status_check,status IN ('draft', 'published')"`
	SourceDigest string     `gorm:"not null;default:'';index:releases_source_digest"`
	PublishedAt  *time.Time `gorm:"type:timestamptz;index:releases_published,sort:desc"`
	CreatedAt    time.Time  `gorm:"type:timestamptz;not null;default:now();autoUpdateTime:false"`
	UpdatedAt    time.Time  `gorm:"type:timestamptz;not null;default:now();autoUpdateTime:false"`
}

func (releaseRow) TableName() string { return "releases" }

type apiKeyRow struct {
	ID        int64     `gorm:"primaryKey"`
	Name      string    `gorm:"not null"`
	Prefix    string    `gorm:"not null"`
	Hash      string    `gorm:"not null;uniqueIndex:api_keys_hash_key"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now();autoUpdateTime:false"`
}

func (apiKeyRow) TableName() string { return "api_keys" }

// Store is the GORM-backed persistence adapter.
type Store struct {
	db *gorm.DB
}

// Open connects to PostgreSQL via GORM with a bounded connection pool.
func Open(dsn string) (*Store, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                 logger.Discard,
		SkipDefaultTransaction: true,
		DisableAutomaticPing:   true,
	})
	if err != nil {
		return nil, err
	}
	conns, err := db.DB()
	if err != nil {
		return nil, err
	}
	conns.SetMaxOpenConns(5)
	conns.SetMaxIdleConns(5)
	return &Store{db: db}, nil
}

// New wraps an existing *gorm.DB (useful for tests or custom dialectors).
func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

type migrationStep struct {
	version string
	apply   func(tx *gorm.DB) error
}

// Migrate runs versioned, transactional, idempotent schema migrations (DM-7, DA-5).
func (s *Store) Migrate(ctx context.Context) error {
	if err := s.db.WithContext(ctx).AutoMigrate(&schemaMigrationRow{}); err != nil {
		return err
	}
	steps := []migrationStep{
		{
			version: "001_initial_tables",
			apply: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&settingRow{}, &pageRow{}, &releaseRow{}, &apiKeyRow{})
			},
		},
	}
	for _, step := range steps {
		if err := s.applyStep(ctx, step); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) applyStep(ctx context.Context, step migrationStep) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing schemaMigrationRow
		err := tx.Clauses(clause.Eq{Column: clause.Column{Name: "version"}, Value: step.version}).First(&existing).Error
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := step.apply(tx); err != nil {
			return err
		}
		rec := schemaMigrationRow{Version: step.version, AppliedAt: time.Now().UTC()}
		return tx.Create(&rec).Error
	})
}

func (s *Store) Ping(ctx context.Context) error {
	var count int64
	return s.db.WithContext(ctx).Model(&schemaMigrationRow{}).Limit(1).Count(&count).Error
}

func (s *Store) LoadLanding(ctx context.Context) (domain.Landing, error) {
	var row pageRow
	err := s.db.WithContext(ctx).
		Clauses(clause.Eq{Column: clause.Column{Name: "slug"}, Value: "home"}).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Landing{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Landing{}, err
	}
	return domain.ParseLandingJSON(row.Body), nil
}

func (s *Store) SaveLanding(ctx context.Context, landing domain.Landing, now time.Time) error {
	body, err := domain.MarshalLandingJSON(landing)
	if err != nil {
		return err
	}
	row := pageRow{Slug: "home", Title: landing.MetaTitle, Body: body, UpdatedAt: now.UTC()}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "slug"}},
			DoUpdates: clause.AssignmentColumns([]string{"title", "body", "updated_at"}),
		}).Create(&row).Error
	})
}

func (s *Store) ListPages(ctx context.Context, limit, offset int) ([]domain.Page, error) {
	if limit <= 0 {
		limit = defaultListLimit
	}
	var rows []pageRow
	err := s.db.WithContext(ctx).
		Clauses(
			clause.Neq{Column: clause.Column{Name: "slug"}, Value: "home"},
			clause.OrderBy{Columns: []clause.OrderByColumn{{Column: clause.Column{Name: "slug"}, Desc: false}}},
		).
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.Page, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Page{Slug: r.Slug, Title: r.Title, Body: r.Body, UpdatedAt: r.UpdatedAt})
	}
	return out, nil
}

func (s *Store) LoadPage(ctx context.Context, slug string) (domain.Page, error) {
	var row pageRow
	err := s.db.WithContext(ctx).
		Clauses(clause.Eq{Column: clause.Column{Name: "slug"}, Value: slug}).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Page{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Page{}, err
	}
	return domain.Page{Slug: row.Slug, Title: row.Title, Body: row.Body, UpdatedAt: row.UpdatedAt}, nil
}

func (s *Store) SavePage(ctx context.Context, p domain.Page, now time.Time) (domain.Page, error) {
	ts := now.UTC()
	row := pageRow{Slug: p.Slug, Title: p.Title, Body: p.Body, UpdatedAt: ts}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "slug"}},
			DoUpdates: clause.AssignmentColumns([]string{"title", "body", "updated_at"}),
		}).Create(&row).Error
	})
	if err != nil {
		return domain.Page{}, err
	}
	p.UpdatedAt = ts
	return p, nil
}

func (s *Store) DeletePage(ctx context.Context, slug string) error {
	res := s.db.WithContext(ctx).
		Clauses(
			clause.Eq{Column: clause.Column{Name: "slug"}, Value: slug},
			clause.Neq{Column: clause.Column{Name: "slug"}, Value: "home"},
		).
		Delete(&pageRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func rowToRelease(r releaseRow) domain.Release {
	return domain.Release{
		ID:           r.ID,
		Slug:         r.Slug,
		DateKey:      r.DateKey,
		Stardate:     r.Stardate,
		Title:        r.Title,
		Subtitle:     r.Subtitle,
		Body:         r.Body,
		Tags:         domain.SplitCSV(r.Tags),
		Repos:        domain.SplitCSV(r.Repos),
		Minutes:      r.Minutes,
		Status:       domain.ReleaseStatus(r.Status),
		SourceDigest: r.SourceDigest,
		PublishedAt:  r.PublishedAt,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}

func releaseOrdering() clause.OrderBy {
	return clause.OrderBy{Columns: []clause.OrderByColumn{
		{Column: clause.Column{Name: "date_key"}, Desc: true},
		{Column: clause.Column{Name: "published_at"}, Desc: true},
		{Column: clause.Column{Name: "id"}, Desc: true},
	}}
}

func publishedClauses(now time.Time) []clause.Expression {
	return []clause.Expression{
		clause.Eq{Column: clause.Column{Name: "status"}, Value: string(domain.StatusPublished)},
		clause.Or(
			clause.Eq{Column: clause.Column{Name: "published_at"}, Value: nil},
			clause.Lte{Column: clause.Column{Name: "published_at"}, Value: now.UTC()},
		),
	}
}

func (s *Store) ListReleases(ctx context.Context, filter domain.ReleaseFilter) ([]domain.Release, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	exprs := make([]clause.Expression, 0, 4)
	if filter.OnlyPublished {
		exprs = append(exprs, publishedClauses(filter.Now)...)
	} else if filter.Status != "" {
		exprs = append(exprs, clause.Eq{Column: clause.Column{Name: "status"}, Value: string(filter.Status)})
	}
	exprs = append(exprs, releaseOrdering())
	var rows []releaseRow
	err := s.db.WithContext(ctx).Model(&releaseRow{}).Clauses(exprs...).Limit(limit).Offset(filter.Offset).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.Release, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowToRelease(r))
	}
	return out, nil
}

// NeighborReleases projects only slug/date_key/title (never Body) for prev/next navigation (DA-8).
func (s *Store) NeighborReleases(ctx context.Context, slug string, now time.Time) (*domain.ReleaseSummary, *domain.ReleaseSummary, error) {
	exprs := append(publishedClauses(now), releaseOrdering())
	var rows []struct {
		Slug    string
		DateKey string
		Title   string
	}
	err := s.db.WithContext(ctx).
		Model(&releaseRow{}).
		Select([]string{"slug", "date_key", "title"}).
		Clauses(exprs...).
		Limit(defaultListLimit).
		Find(&rows).Error
	if err != nil {
		return nil, nil, err
	}
	for i, item := range rows {
		if item.Slug != slug {
			continue
		}
		var prev, next *domain.ReleaseSummary
		if i > 0 {
			n := domain.ReleaseSummary{Slug: rows[i-1].Slug, DateKey: rows[i-1].DateKey, Title: rows[i-1].Title}
			next = &n
		}
		if i+1 < len(rows) {
			p := domain.ReleaseSummary{Slug: rows[i+1].Slug, DateKey: rows[i+1].DateKey, Title: rows[i+1].Title}
			prev = &p
		}
		return prev, next, nil
	}
	return nil, nil, nil
}

func (s *Store) LoadRelease(ctx context.Context, slug string) (domain.Release, error) {
	var row releaseRow
	err := s.db.WithContext(ctx).
		Clauses(clause.Eq{Column: clause.Column{Name: "slug"}, Value: slug}).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Release{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Release{}, err
	}
	return rowToRelease(row), nil
}

func (s *Store) CreateRelease(ctx context.Context, in domain.Release, now time.Time) (domain.Release, bool, error) {
	var out domain.Release
	var created bool
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if in.SourceDigest != "" {
			var existing releaseRow
			err := tx.Clauses(clause.Eq{Column: clause.Column{Name: "source_digest"}, Value: in.SourceDigest}).First(&existing).Error
			if err == nil {
				out = rowToRelease(existing)
				created = false
				return nil
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		ts := now.UTC()
		row := releaseRow{
			Slug:         in.Slug,
			DateKey:      in.DateKey,
			Stardate:     in.Stardate,
			Title:        in.Title,
			Subtitle:     in.Subtitle,
			Body:         in.Body,
			Tags:         domain.JoinCSV(in.Tags),
			Repos:        domain.JoinCSV(in.Repos),
			Minutes:      in.Minutes,
			Status:       string(in.Status),
			SourceDigest: in.SourceDigest,
			PublishedAt:  in.PublishedAt,
			CreatedAt:    ts,
			UpdatedAt:    ts,
		}
		if err := tx.Create(&row).Error; err != nil {
			if isUniqueErr(err) {
				return domain.ErrConflict
			}
			return err
		}
		out = rowToRelease(row)
		created = true
		return nil
	})
	return out, created, err
}

func (s *Store) UpdateRelease(ctx context.Context, slug string, in domain.Release, now time.Time) (domain.Release, error) {
	var out domain.Release
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row releaseRow
		err := tx.Clauses(clause.Eq{Column: clause.Column{Name: "slug"}, Value: slug}).First(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		row.Slug = in.Slug
		row.DateKey = in.DateKey
		row.Stardate = in.Stardate
		row.Title = in.Title
		row.Subtitle = in.Subtitle
		row.Body = in.Body
		row.Tags = domain.JoinCSV(in.Tags)
		row.Repos = domain.JoinCSV(in.Repos)
		row.Minutes = in.Minutes
		row.Status = string(in.Status)
		if in.SourceDigest != "" {
			row.SourceDigest = in.SourceDigest
		}
		if in.Status == domain.StatusPublished && row.PublishedAt == nil {
			ts := now.UTC()
			row.PublishedAt = &ts
		} else if in.PublishedAt != nil {
			row.PublishedAt = in.PublishedAt
		}
		row.UpdatedAt = now.UTC()
		if err := tx.Save(&row).Error; err != nil {
			if isUniqueErr(err) {
				return domain.ErrConflict
			}
			return err
		}
		out = rowToRelease(row)
		return nil
	})
	return out, err
}

func (s *Store) DeleteRelease(ctx context.Context, slug string) error {
	res := s.db.WithContext(ctx).
		Clauses(clause.Eq{Column: clause.Column{Name: "slug"}, Value: slug}).
		Delete(&releaseRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) KeyExists(ctx context.Context, hash string) (bool, error) {
	var n int64
	err := s.db.WithContext(ctx).
		Model(&apiKeyRow{}).
		Clauses(clause.Eq{Column: clause.Column{Name: "hash"}, Value: hash}).
		Count(&n).Error
	return n > 0, err
}

func (s *Store) ListKeys(ctx context.Context, limit, offset int) ([]domain.APIKey, error) {
	if limit <= 0 {
		limit = defaultListLimit
	}
	var rows []apiKeyRow
	err := s.db.WithContext(ctx).
		Clauses(clause.OrderBy{Columns: []clause.OrderByColumn{{Column: clause.Column{Name: "id"}, Desc: false}}}).
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.APIKey, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.APIKey{ID: r.ID, Name: r.Name, Prefix: r.Prefix, Hash: r.Hash, CreatedAt: r.CreatedAt})
	}
	return out, nil
}

func (s *Store) CreateKey(ctx context.Context, name, prefix, hash string, now time.Time) (domain.APIKey, error) {
	row := apiKeyRow{Name: name, Prefix: prefix, Hash: hash, CreatedAt: now.UTC()}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isUniqueErr(err) {
			return domain.APIKey{}, domain.ErrConflict
		}
		return domain.APIKey{}, err
	}
	return domain.APIKey{ID: row.ID, Name: row.Name, Prefix: row.Prefix, Hash: row.Hash, CreatedAt: row.CreatedAt}, nil
}

func (s *Store) DeleteKey(ctx context.Context, id int64) error {
	res := s.db.WithContext(ctx).
		Clauses(clause.Eq{Column: clause.Column{Name: "id"}, Value: id}).
		Delete(&apiKeyRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ResetAll removes all site content rows inside one transaction (gated by seed.CheckLocalEnvironment).
func (s *Store) ResetAll(ctx context.Context) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, m := range []any{&releaseRow{}, &pageRow{}, &apiKeyRow{}, &settingRow{}} {
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(m).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func isUniqueErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint")
}
