package main

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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

// releaseRow stores one daily engineering release note / ship's log transmission.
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

var tables = []any{&settingRow{}, &pageRow{}, &releaseRow{}, &apiKeyRow{}}

type server struct {
	db  *gorm.DB
	cfg config
	tpl *template.Template
}

func (s *server) migrate(ctx context.Context) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, model := range tables {
			if err := addMissing(tx, model); err != nil {
				return err
			}
		}
		return nil
	})
}

func addMissing(tx *gorm.DB, model any) error {
	m := tx.Migrator()
	if !m.HasTable(model) {
		return m.CreateTable(model)
	}
	stmt := &gorm.Statement{DB: tx}
	if err := stmt.Parse(model); err != nil {
		return err
	}
	for _, name := range stmt.Schema.DBNames {
		if !m.HasColumn(model, name) {
			if err := m.AddColumn(model, name); err != nil {
				return err
			}
		}
	}
	for _, idx := range stmt.Schema.ParseIndexes() {
		if !m.HasIndex(model, idx.Name) {
			if err := m.CreateIndex(model, idx.Name); err != nil {
				return err
			}
		}
	}
	for _, chk := range stmt.Schema.ParseCheckConstraints() {
		if !m.HasConstraint(model, chk.Name) {
			if err := m.CreateConstraint(model, chk.Name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *server) seed(ctx context.Context) error {
	var n int64
	if err := s.db.WithContext(ctx).Model(&settingRow{}).Where("key = ?", "holonet_seeded_v1").Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	home := seedHome()
	if existing, err := s.loadHomeRaw(ctx); err == nil {
		if existing.Portrait != "" {
			home.Portrait = existing.Portrait
		}
		if existing.Cover != "" {
			home.Cover = existing.Cover
		}
	}
	if err := s.saveHome(ctx, home); err != nil {
		return err
	}
	for _, p := range seedPages() {
		var count int64
		_ = s.db.WithContext(ctx).Model(&pageRow{}).Where("slug = ?", p.Slug).Count(&count).Error
		if count == 0 {
			_ = s.savePage(ctx, p)
		}
	}
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&settingRow{
		Key:   "holonet_seeded_v1",
		Value: time.Now().UTC().Format(time.RFC3339),
	}).Error
}

func (s *server) loadHomeRaw(ctx context.Context) (Home, error) {
	var row pageRow
	if err := s.db.WithContext(ctx).Where("slug = ?", "home").First(&row).Error; err != nil {
		return Home{}, err
	}
	return parseHomeJSON(row.Body), nil
}

func (s *server) loadHome(ctx context.Context) (Home, error) {
	h, err := s.loadHomeRaw(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return seedHome(), nil
		}
		return Home{}, err
	}
	return h, nil
}

func (s *server) saveHome(ctx context.Context, home Home) error {
	body, err := json.Marshal(home)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	row := pageRow{Slug: "home", Title: home.MetaTitle, Body: string(body), UpdatedAt: now}
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "slug"}},
		DoUpdates: clause.AssignmentColumns([]string{"title", "body", "updated_at"}),
	}).Create(&row).Error
}

func (s *server) listPages(ctx context.Context) ([]Page, error) {
	var rows []pageRow
	if err := s.db.WithContext(ctx).Where("slug <> ?", "home").Order("slug asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Page, 0, len(rows))
	for _, r := range rows {
		out = append(out, Page{Slug: r.Slug, Title: r.Title, Body: r.Body, UpdatedAt: r.UpdatedAt})
	}
	return out, nil
}

func (s *server) loadPage(ctx context.Context, slug string) (Page, error) {
	var row pageRow
	if err := s.db.WithContext(ctx).Where("slug = ?", slug).First(&row).Error; err != nil {
		return Page{}, err
	}
	return Page{Slug: row.Slug, Title: row.Title, Body: row.Body, UpdatedAt: row.UpdatedAt}, nil
}

func (s *server) savePage(ctx context.Context, p Page) error {
	now := time.Now().UTC()
	row := pageRow{Slug: p.Slug, Title: p.Title, Body: p.Body, UpdatedAt: now}
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "slug"}},
		DoUpdates: clause.AssignmentColumns([]string{"title", "body", "updated_at"}),
	}).Create(&row).Error
}

func (s *server) deletePage(ctx context.Context, slug string) error {
	return s.db.WithContext(ctx).Where("slug = ? AND slug <> ?", slug, "home").Delete(&pageRow{}).Error
}

func rowToRelease(r releaseRow) Release {
	return Release{
		ID:           r.ID,
		Slug:         r.Slug,
		DateKey:      r.DateKey,
		Stardate:     r.Stardate,
		Title:        r.Title,
		Subtitle:     r.Subtitle,
		Body:         r.Body,
		Tags:         splitCSV(r.Tags),
		Repos:        splitCSV(r.Repos),
		Minutes:      r.Minutes,
		Status:       r.Status,
		SourceDigest: r.SourceDigest,
		PublishedAt:  r.PublishedAt,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}

func (s *server) listReleases(ctx context.Context, onlyPublished bool, limit int) ([]Release, error) {
	q := s.db.WithContext(ctx).Model(&releaseRow{})
	if onlyPublished {
		q = q.Where("status = ? AND (published_at IS NULL OR published_at <= ?)", statusPublished, time.Now().UTC())
	}
	q = q.Order("date_key desc, published_at desc, id desc")
	if limit > 0 {
		q = q.Limit(limit)
	}
	var rows []releaseRow
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Release, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowToRelease(r))
	}
	return out, nil
}

func (s *server) loadRelease(ctx context.Context, slug string) (Release, error) {
	var row releaseRow
	if err := s.db.WithContext(ctx).Where("slug = ?", slug).First(&row).Error; err != nil {
		return Release{}, err
	}
	return rowToRelease(row), nil
}

func (s *server) findReleaseByDigest(ctx context.Context, digest string) (Release, bool, error) {
	if digest == "" {
		return Release{}, false, nil
	}
	var row releaseRow
	err := s.db.WithContext(ctx).Where("source_digest = ?", digest).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Release{}, false, nil
	}
	if err != nil {
		return Release{}, false, err
	}
	return rowToRelease(row), true, nil
}

func (s *server) createRelease(ctx context.Context, in Release) (Release, bool, error) {
	if existing, ok, err := s.findReleaseByDigest(ctx, in.SourceDigest); err != nil {
		return Release{}, false, err
	} else if ok {
		return existing, false, nil
	}
	now := time.Now().UTC()
	row := releaseRow{
		Slug:         in.Slug,
		DateKey:      in.DateKey,
		Stardate:     in.Stardate,
		Title:        in.Title,
		Subtitle:     in.Subtitle,
		Body:         in.Body,
		Tags:         joinCSV(in.Tags),
		Repos:        joinCSV(in.Repos),
		Minutes:      in.Minutes,
		Status:       in.Status,
		SourceDigest: in.SourceDigest,
		PublishedAt:  in.PublishedAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return Release{}, false, err
	}
	return rowToRelease(row), true, nil
}

func (s *server) updateRelease(ctx context.Context, slug string, in Release) (Release, error) {
	var row releaseRow
	if err := s.db.WithContext(ctx).Where("slug = ?", slug).First(&row).Error; err != nil {
		return Release{}, err
	}
	row.Slug = in.Slug
	row.DateKey = in.DateKey
	row.Stardate = in.Stardate
	row.Title = in.Title
	row.Subtitle = in.Subtitle
	row.Body = in.Body
	row.Tags = joinCSV(in.Tags)
	row.Repos = joinCSV(in.Repos)
	row.Minutes = in.Minutes
	row.Status = in.Status
	if in.SourceDigest != "" {
		row.SourceDigest = in.SourceDigest
	}
	if in.Status == statusPublished && row.PublishedAt == nil {
		now := time.Now().UTC()
		row.PublishedAt = &now
	} else if in.PublishedAt != nil {
		row.PublishedAt = in.PublishedAt
	}
	row.UpdatedAt = time.Now().UTC()
	if err := s.db.WithContext(ctx).Save(&row).Error; err != nil {
		return Release{}, err
	}
	return rowToRelease(row), nil
}

func (s *server) deleteRelease(ctx context.Context, slug string) error {
	res := s.db.WithContext(ctx).Where("slug = ?", slug).Delete(&releaseRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *server) keyOK(ctx context.Context, hash string) bool {
	var n int64
	if err := s.db.WithContext(ctx).Model(&apiKeyRow{}).Where("hash = ?", hash).Count(&n).Error; err != nil {
		return false
	}
	return n > 0
}

func (s *server) listKeys(ctx context.Context) ([]apiKeyRow, error) {
	var rows []apiKeyRow
	err := s.db.WithContext(ctx).Order("id asc").Find(&rows).Error
	return rows, err
}

func (s *server) createKey(ctx context.Context, name, prefix, hash string) (apiKeyRow, error) {
	row := apiKeyRow{Name: name, Prefix: prefix, Hash: hash, CreatedAt: time.Now().UTC()}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return apiKeyRow{}, err
	}
	return row, nil
}

func (s *server) deleteKey(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&apiKeyRow{}).Error
}

func (s *server) writePhoto(field string, raw []byte) (string, error) {
	if field != "portrait" && field != "cover" {
		return "", errors.New("photo must be portrait or cover")
	}
	jpg, err := preparePhoto(raw)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(s.cfg.MediaDir, 0o755); err != nil {
		return "", err
	}
	name := field + ".jpg"
	dst := filepath.Join(s.cfg.MediaDir, name)
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, jpg, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return "/media/" + name, nil
}
