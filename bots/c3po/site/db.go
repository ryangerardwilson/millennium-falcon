package main

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The row types are the schema. migrate creates from them whatever a database lacks.

// settingRow is one stored setting: the weekly publishing slot, or the mark that the site was seeded.
type settingRow struct {
	Key   string `gorm:"primaryKey"`
	Value string `gorm:"not null"`
}

func (settingRow) TableName() string { return "settings" }

// pageRow is one page. The landing page is the row with slug home, whose body is the Home as JSON.
type pageRow struct {
	Slug      string    `gorm:"primaryKey"`
	Title     string    `gorm:"not null"`
	Body      string    `gorm:"not null"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;default:now();autoUpdateTime:false"`
}

func (pageRow) TableName() string { return "pages" }

// postRow is one essay. It is public once published_at has passed by the database clock.
type postRow struct {
	Slug        string    `gorm:"primaryKey"`
	Title       string    `gorm:"not null"`
	Body        string    `gorm:"not null;default:''"`
	PublishedAt time.Time `gorm:"type:timestamptz;not null;index:posts_published,sort:desc;index:posts_mail_owed,where:mail_status <> 'sent'"`
	Minutes     int       `gorm:"type:integer;not null;default:4;check:posts_minutes_check,minutes >= 1 AND minutes <= 119"`
	Popular     bool      `gorm:"not null;default:false"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;not null;default:now();autoUpdateTime:false"`
	MailStatus  string    `gorm:"type:text;not null;default:queued;check:posts_mail_status_check,mail_status IN ('queued', 'sending', 'sent')"`
}

func (postRow) TableName() string { return "posts" }

// subscriberRow is one address on the list. created_at decides which essays it is owed.
type subscriberRow struct {
	Email     string    `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now();autoCreateTime:false"`
}

func (subscriberRow) TableName() string { return "subscribers" }

// apiKeyRow is one API key. Only the hash of the token is stored.
type apiKeyRow struct {
	ID        int64     `gorm:"primaryKey"`
	Name      string    `gorm:"not null"`
	Prefix    string    `gorm:"not null"`
	Hash      string    `gorm:"not null;uniqueIndex:api_keys_hash_key"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now();autoCreateTime:false"`
}

func (apiKeyRow) TableName() string { return "api_keys" }

// letterRow records one letter: its kind, the address, and for an essay letter the essay slug in ref.
type letterRow struct {
	Kind   string    `gorm:"primaryKey"`
	Email  string    `gorm:"primaryKey"`
	Ref    string    `gorm:"primaryKey;not null;default:''"`
	SentAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (letterRow) TableName() string { return "letters" }

// lockRow is a row a transaction locks so that it runs alone. The one row is queueLock.
type lockRow struct {
	Name string `gorm:"primaryKey"`
}

func (lockRow) TableName() string { return "locks" }

// tables are the site's tables, in the order a new database creates them.
var tables = []any{&settingRow{}, &pageRow{}, &postRow{}, &subscriberRow{}, &apiKeyRow{}, &letterRow{}, &lockRow{}}

// essayKind is the kind of the letter that mails an essay.
const essayKind = "essay"

// postColumns are the columns a Post is read from.
var postColumns = []string{"slug", "title", "body", "published_at", "minutes", "popular"}

// latestFirst orders essays by publish time, latest first, then by slug.
const latestFirst = "published_at desc, slug"

type server struct {
	db  *gorm.DB
	cfg config
	tpl *template.Template
}

// migrate brings the database up to the row types through GORM's migrator, in one transaction. It creates a
// missing table and adds the columns, indexes, and checks an older table lacks. It never alters or drops
// anything, so stored rows are never rewritten, and a new column needs a default.
func (s *server) migrate(ctx context.Context) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, model := range tables {
			if err := addMissing(tx, model); err != nil {
				return err
			}
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&lockRow{Name: queueLock}).Error
	})
}

// addMissing creates the table for model, or adds what an older copy of that table lacks.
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

// seed fills a new database with the site, once.
//
// LD-5: this seed is the published site, not dummy data, so it holds real copy. A separate local fixture
// would allow removing this exception.
func (s *server) seed(ctx context.Context) error {
	var n int64
	if err := s.db.WithContext(ctx).Model(&settingRow{}).Where("key = ?", "seeded").Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	home, err := normalizeHome(seedHome())
	if err != nil {
		return err
	}
	if err := s.saveHome(ctx, home); err != nil {
		return err
	}
	for _, post := range seedPosts() {
		post, err = normalizePost(post)
		if err != nil {
			return err
		}
		if err := s.savePost(ctx, post); err != nil {
			return err
		}
	}
	for _, page := range seedPages() {
		page, err = normalizePage(page)
		if err != nil {
			return err
		}
		if err := s.savePage(ctx, page); err != nil {
			return err
		}
	}
	return s.setSetting(ctx, "seeded", "1")
}

func (s *server) loadHome(ctx context.Context) (Home, error) {
	var row pageRow
	if err := s.db.WithContext(ctx).Select("body").Where("slug = ?", "home").Take(&row).Error; err != nil {
		return Home{}, err
	}
	var home Home
	if err := json.Unmarshal([]byte(row.Body), &home); err != nil {
		return Home{}, err
	}
	return home, nil
}

func (s *server) saveHome(ctx context.Context, home Home) error {
	raw, err := json.Marshal(home)
	if err != nil {
		return err
	}
	return s.putPage(ctx, pageRow{Slug: "home", Title: home.MetaTitle, Body: string(raw)})
}

// upsert replaces the named columns of the row whose key is already taken.
func upsert(key string, columns ...string) clause.OnConflict {
	return clause.OnConflict{Columns: []clause.Column{{Name: key}}, DoUpdates: clause.AssignmentColumns(columns)}
}

// putPage writes a page over the one with its slug. updated_at takes the database default, now().
func (s *server) putPage(ctx context.Context, row pageRow) error {
	return s.db.WithContext(ctx).Clauses(upsert("slug", "title", "body", "updated_at")).Create(&row).Error
}

// post is the essay a row holds, New as of now.
func (r postRow) post(now time.Time) Post {
	at := r.PublishedAt
	return Post{Slug: r.Slug, Title: r.Title, Body: r.Body, PublishedAt: &at, Minutes: r.Minutes, Popular: r.Popular, New: isNew(&at, now)}
}

// findPosts reads the essays q selects, in its order. q is on the server's database or a transaction.
func findPosts(q *gorm.DB) ([]Post, error) {
	var rows []postRow
	if err := q.Select(postColumns).Find(&rows).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	var out []Post
	for _, row := range rows {
		out = append(out, row.post(now))
	}
	return out, nil
}

func (s *server) publishedPosts(ctx context.Context) ([]Post, error) {
	return findPosts(s.db.WithContext(ctx).Where("published_at <= now()").Order(latestFirst))
}

func (s *server) popularPosts(ctx context.Context) ([]Post, error) {
	return findPosts(s.db.WithContext(ctx).Where("popular AND published_at <= now()").Order(latestFirst).Limit(3))
}

func (s *server) recentPosts(ctx context.Context) ([]Post, error) {
	return findPosts(s.db.WithContext(ctx).Where("published_at <= now()").Order(latestFirst).Limit(3))
}

// allPosts is every essay, public and queued, latest publish time first.
func (s *server) allPosts(ctx context.Context) ([]Post, error) {
	return findPosts(s.db.WithContext(ctx).Order(latestFirst))
}

func (s *server) searchPosts(ctx context.Context, query string) ([]Post, error) {
	pattern := like(query)
	return findPosts(s.db.WithContext(ctx).Where("published_at <= now()").
		Where(`(title ILIKE ? ESCAPE '\' OR body ILIKE ? ESCAPE '\')`, pattern, pattern).
		Order("published_at desc").Limit(20))
}

func like(query string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query)
	return "%" + escaped + "%"
}

func (s *server) loadPost(ctx context.Context, slug string) (Post, error) {
	var row postRow
	if err := s.db.WithContext(ctx).Select(postColumns).Where("slug = ?", slug).Take(&row).Error; err != nil {
		return Post{}, err
	}
	return row.post(time.Now()), nil
}

// savePost writes an essay over the one with its slug and leaves that essay's mail status as it was.
func (s *server) savePost(ctx context.Context, post Post) error {
	row := postRow{Slug: post.Slug, Title: post.Title, Body: post.Body, PublishedAt: *post.PublishedAt, Minutes: post.Minutes, Popular: post.Popular}
	return s.db.WithContext(ctx).Clauses(upsert("slug", "title", "body", "published_at", "minutes", "popular", "updated_at")).Create(&row).Error
}

func (s *server) loadPage(ctx context.Context, slug string) (Page, error) {
	var row pageRow
	err := s.db.WithContext(ctx).Select("slug", "title", "body").Where("slug = ?", slug).Take(&row).Error
	return Page{Slug: row.Slug, Title: row.Title, Body: row.Body}, err
}

func (s *server) savePage(ctx context.Context, page Page) error {
	return s.putPage(ctx, pageRow{Slug: page.Slug, Title: page.Title, Body: page.Body})
}

func (s *server) deletePage(ctx context.Context, slug string) error {
	return s.db.WithContext(ctx).Where("slug = ?", slug).Delete(&pageRow{}).Error
}

func (s *server) listPages(ctx context.Context) ([]Page, error) {
	var rows []pageRow
	if err := s.db.WithContext(ctx).Select("slug", "title", "body").Where("slug <> ?", "home").Order("title").Find(&rows).Error; err != nil {
		return nil, err
	}
	var out []Page
	for _, row := range rows {
		out = append(out, Page{Slug: row.Slug, Title: row.Title, Body: row.Body})
	}
	return out, nil
}

func (s *server) guides(ctx context.Context) ([]Page, error) {
	pages, err := s.listPages(ctx)
	if err != nil {
		return nil, err
	}
	var out []Page
	for _, page := range pages {
		if isGuide(page.Slug) {
			out = append(out, page)
		}
	}
	return out, nil
}

func (s *server) addSubscriber(ctx context.Context, email string) (bool, error) {
	res := s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&subscriberRow{Email: email})
	return res.RowsAffected > 0, res.Error
}

// claimLetter records an essay letter before it is sent, and only while the essay is sending and the address is
// still subscribed. False means this run must not send it: the letter is already recorded, by an earlier run or
// one running now, or the essay or the subscriber is gone. Recording first means a retried run never mails a
// subscriber twice; a crash between the record and Gmail's answer loses that one letter instead. The essay and
// subscriber rows stay share-locked until the record commits, so neither changes between the check and the record.
func (s *server) claimLetter(ctx context.Context, email, slug string) (bool, error) {
	claimed := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		share := clause.Locking{Strength: clause.LockingStrengthShare}
		var post postRow
		if err := tx.Clauses(share).Select("slug").Where("slug = ? AND mail_status = ?", slug, string(mailSending)).Take(&post).Error; err != nil {
			return absentOK(err)
		}
		var sub subscriberRow
		if err := tx.Clauses(share).Select("email").Where("email = ?", email).Take(&sub).Error; err != nil {
			return absentOK(err)
		}
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&letterRow{Kind: essayKind, Email: email, Ref: slug})
		claimed = res.RowsAffected == 1
		return res.Error
	})
	return claimed, err
}

// dropLetter removes the record of a letter Gmail refused, so the next run sends it.
func (s *server) dropLetter(ctx context.Context, email, slug string) error {
	return s.db.WithContext(ctx).Where("kind = ? AND email = ? AND ref = ?", essayKind, email, slug).Delete(&letterRow{}).Error
}

func (s *server) dropSubscriber(ctx context.Context, email string) error {
	return s.db.WithContext(ctx).Where("email = ?", email).Delete(&subscriberRow{}).Error
}

func (s *server) subscriberCount(ctx context.Context) (int, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&subscriberRow{}).Count(&n).Error
	return int(n), err
}

type KeyRow struct {
	ID      int64
	Name    string
	Prefix  string
	Created time.Time
}

// insertKey stores a new key by the hash of its token and answers the key's id.
func (s *server) insertKey(ctx context.Context, name, prefix, hash string) (int64, error) {
	row := apiKeyRow{Name: name, Prefix: prefix, Hash: hash}
	err := s.db.WithContext(ctx).Create(&row).Error
	return row.ID, err
}

func (s *server) listKeys(ctx context.Context) ([]KeyRow, error) {
	var rows []apiKeyRow
	if err := s.db.WithContext(ctx).Select("id", "name", "prefix", "created_at").Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	var out []KeyRow
	for _, row := range rows {
		out = append(out, KeyRow{ID: row.ID, Name: row.Name, Prefix: row.Prefix, Created: row.CreatedAt})
	}
	return out, nil
}

func (s *server) deleteKey(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&apiKeyRow{}).Error
}

func (s *server) keyOK(ctx context.Context, hash string) bool {
	var n int64
	err := s.db.WithContext(ctx).Model(&apiKeyRow{}).Where("hash = ?", hash).Count(&n).Error
	return err == nil && n == 1
}

func (s *server) setSetting(ctx context.Context, key, value string) error {
	return putSetting(s.db.WithContext(ctx), key, value)
}

// putSetting writes one setting through db, the server's database or a transaction.
func putSetting(db *gorm.DB, key, value string) error {
	return db.Clauses(upsert("key", "value")).Create(&settingRow{Key: key, Value: value}).Error
}

func missing(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

// absentOK treats a missing row as no error.
func absentOK(err error) error {
	if missing(err) {
		return nil
	}
	return err
}
