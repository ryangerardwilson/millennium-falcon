package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// queueLock names the lock row that every queue edit and mail claim holds for its transaction, so they run
// one at a time and a slug never changes while it is being claimed.
const queueLock = "queue"

var errQueueMoved = errors.New("the queue changed while saving")

// queueState is one locked view of the queue inside a transaction.
type queueState struct {
	tx       *gorm.DB
	now      time.Time
	cad      cadence
	all      []queueItem
	reserved []string
	renamed  []slotChange
}

// queueView is the queue a write leaves, read inside its transaction: every essay, latest first, the weekly
// slot, and the essays the write renamed. It is the answer a client replaces its copy of the queue with.
type queueView struct {
	posts   []Post
	cad     cadence
	renamed []slotChange
}

// follow is the slug an essay has after the write.
func (v queueView) follow(slug string) string {
	for _, c := range v.renamed {
		if c.From == slug {
			return c.To
		}
	}
	return slug
}

func (v queueView) find(slug string) (Post, bool) {
	for _, post := range v.posts {
		if post.Slug == slug {
			return post, true
		}
	}
	return Post{}, false
}

// loadCadence reads the weekly slot through db, the server's database or a transaction.
func (s *server) loadCadence(ctx context.Context, db *gorm.DB) (cadence, error) {
	var rows []settingRow
	if err := db.WithContext(ctx).Where("key IN ?", []string{"publish_weekday", "publish_time", "publish_zone"}).Find(&rows).Error; err != nil {
		return cadence{}, err
	}
	values := map[string]string{}
	for _, row := range rows {
		values[row.Key] = row.Value
	}
	c := cadenceFrom(values["publish_weekday"], values["publish_time"], values["publish_zone"])
	siteZone.Store(c.Zone)
	return c, nil
}

func queueItems(tx *gorm.DB) ([]queueItem, error) {
	var rows []postRow
	if err := tx.Select("slug", "title", "published_at").Find(&rows).Error; err != nil {
		return nil, err
	}
	var out []queueItem
	for _, row := range rows {
		out = append(out, queueItem{Slug: row.Slug, Title: row.Title, At: row.PublishedAt})
	}
	return out, nil
}

// orphanRefs are essay slugs that were mailed and later deleted. A new essay must not reuse one.
func orphanRefs(tx *gorm.DB) ([]string, error) {
	var refs []string
	err := tx.Model(&letterRow{}).Distinct("ref").
		Where("kind = ? AND ref <> ? AND ref NOT IN (?)", essayKind, "", tx.Model(&postRow{}).Select("slug")).
		Pluck("ref", &refs).Error
	return refs, err
}

// lockQueue holds the queue lock until tx ends and answers the database clock once the lock is held.
func lockQueue(tx *gorm.DB) (time.Time, error) {
	var lock lockRow
	if err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).Where("name = ?", queueLock).Take(&lock).Error; err != nil {
		// %v, not %w: a missing lock row is a broken database, not a missing essay.
		return time.Time{}, fmt.Errorf("queue lock: %v", err)
	}
	var now time.Time
	err := tx.Model(&lockRow{}).Select("clock_timestamp()").Where("name = ?", queueLock).Scan(&now).Error
	return now, err
}

// withQueue runs fn on the locked queue and answers the queue fn left, read before the commit.
func (s *server) withQueue(ctx context.Context, fn func(q *queueState) error) (queueView, error) {
	var view queueView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := &queueState{tx: tx}
		var err error
		if q.now, err = lockQueue(tx); err != nil {
			return err
		}
		if q.cad, err = s.loadCadence(ctx, tx); err != nil {
			return err
		}
		if q.all, err = queueItems(tx); err != nil {
			return err
		}
		if q.reserved, err = orphanRefs(tx); err != nil {
			return err
		}
		if err := fn(q); err != nil {
			return err
		}
		posts, err := findPosts(tx.Order(latestFirst))
		if err != nil {
			return err
		}
		view = queueView{posts: posts, cad: q.cad, renamed: q.renamed}
		return nil
	})
	if err != nil {
		return queueView{}, err
	}
	return view, nil
}

// readQueue answers the queue as it stands, for a write that found nothing to change.
func (s *server) readQueue(ctx context.Context) (queueView, error) {
	return s.withQueue(ctx, func(*queueState) error { return nil })
}

func tempSlug(slug string) string {
	return "~queue~" + slug
}

// apply moves future essays and renames them through temporary slugs, carrying letters.ref along.
func (q *queueState) apply(changes []slotChange) error {
	var renamed []slotChange
	for _, c := range changes {
		if c.From == "" {
			continue
		}
		slug := c.From
		if c.To != c.From {
			slug = tempSlug(c.From)
			renamed = append(renamed, c)
			q.renamed = append(q.renamed, c)
		}
		res := q.tx.Model(&postRow{}).Where("slug = ? AND published_at > ?", c.From, q.now).
			Updates(map[string]any{"slug": slug, "published_at": c.At, "updated_at": gorm.Expr("now()")})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return errQueueMoved
		}
		if c.To != c.From {
			if err := q.renameLetters(c.From, slug); err != nil {
				return err
			}
		}
	}
	for _, c := range renamed {
		if err := q.tx.Model(&postRow{}).Where("slug = ?", tempSlug(c.From)).Update("slug", c.To).Error; err != nil {
			return err
		}
		if err := q.renameLetters(tempSlug(c.From), c.To); err != nil {
			return err
		}
	}
	return nil
}

// renameLetters carries the essay letters recorded under one slug over to another.
func (q *queueState) renameLetters(from, to string) error {
	return q.tx.Model(&letterRow{}).Where("kind = ? AND ref = ?", essayKind, from).Update("ref", to).Error
}

func (q *queueState) find(slug string) (queueItem, error) {
	i := indexOf(q.all, slug)
	if i < 0 {
		return queueItem{}, gorm.ErrRecordNotFound
	}
	return q.all[i], nil
}

// queueNew stores a new essay on the next free slot. The caller has checked the text.
func (s *server) queueNew(ctx context.Context, title, body string) (Post, queueView, error) {
	var post Post
	view, err := s.withQueue(ctx, func(q *queueState) error {
		slot := planNew(q.all, q.reserved, title, q.cad, q.now)
		var err error
		post, err = normalizePost(Post{Slug: slot.To, Title: title, Body: body, PublishedAt: &slot.At})
		if err != nil {
			return err
		}
		return q.tx.Create(&postRow{Slug: post.Slug, Title: post.Title, Body: post.Body, PublishedAt: *post.PublishedAt, Minutes: post.Minutes}).Error
	})
	return post, view, err
}

// queueEdit changes the words of an essay. A future essay may take a new slug; a public one keeps its own.
func (s *server) queueEdit(ctx context.Context, slug, title, body string) (Post, queueView, error) {
	view, err := s.withQueue(ctx, func(q *queueState) error {
		item, err := q.find(slug)
		if err != nil {
			return err
		}
		post, err := normalizePost(Post{Slug: slug, Title: title, Body: body, PublishedAt: &item.At})
		if err != nil {
			return err
		}
		words := map[string]any{"title": post.Title, "body": post.Body, "minutes": post.Minutes, "updated_at": gorm.Expr("now()")}
		if err := q.tx.Model(&postRow{}).Where("slug = ?", slug).Updates(words).Error; err != nil {
			return err
		}
		return q.apply(planRetitle(q.all, q.reserved, slug, post.Title, q.cad, q.now))
	})
	if err != nil {
		return Post{}, queueView{}, err
	}
	post, ok := view.find(view.follow(slug))
	if !ok {
		return Post{}, queueView{}, gorm.ErrRecordNotFound
	}
	return post, view, nil
}

// queueDelete removes an essay. A future delete closes the gap in the queue.
func (s *server) queueDelete(ctx context.Context, slug string) (queueView, error) {
	return s.withQueue(ctx, func(q *queueState) error {
		if _, err := q.find(slug); err != nil {
			return err
		}
		changes := planDelete(q.all, q.reserved, slug, q.cad, q.now)
		if err := q.tx.Where("slug = ?", slug).Delete(&postRow{}).Error; err != nil {
			return err
		}
		return q.apply(changes)
	})
}

// queueSwap trades slots with the previous (step -1) or next (step 1) future essay.
func (s *server) queueSwap(ctx context.Context, slug string, step int) (queueView, error) {
	return s.withQueue(ctx, func(q *queueState) error {
		if _, err := q.find(slug); err != nil {
			return err
		}
		changes, err := planSwap(q.all, q.reserved, slug, step, q.cad, q.now)
		if err != nil {
			return err
		}
		return q.apply(changes)
	})
}

// saveCadence stores the weekly slot and re-lays the future queue on it.
func (s *server) saveCadence(ctx context.Context, c cadence) (queueView, error) {
	view, err := s.withQueue(ctx, func(q *queueState) error {
		settings := [][2]string{
			{"publish_weekday", strconv.Itoa(int(c.Weekday))},
			{"publish_time", c.clock()},
			{"publish_zone", c.Zone.String()},
		}
		for _, kv := range settings {
			if err := putSetting(q.tx, kv[0], kv[1]); err != nil {
				return err
			}
		}
		q.cad = c
		return q.apply(planReflow(q.all, q.reserved, c, q.now))
	})
	if err == nil {
		siteZone.Store(c.Zone)
	}
	return view, err
}

// mailTick mails every essay that is due. The queue lock is held only while the essays are claimed; the
// letters go out after it is released, so a queue edit never waits on Gmail.
func (s *server) mailTick(ctx context.Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("mail tick: %v", r)
		}
	}()
	return runMail(ctx, s, s.deliver, s.cfg.Origin)
}

// claimDue moves every public essay that is not sent to sending, in one short transaction under the queue
// lock, and reads the subscribers each still owes a letter. A public essay never moves or changes slug, so
// the letters can go out after the commit. An essay a dead run left sending is claimed again; claimLetter
// keeps that run from mailing anyone twice.
func (s *server) claimDue(ctx context.Context) ([]mailJob, error) {
	var jobs []mailJob
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockQueue(tx); err != nil {
			return err
		}
		var rows []postRow
		err := tx.Model(&rows).Clauses(clause.Returning{}).
			Where("mail_status <> ? AND published_at <= clock_timestamp()", string(mailSent)).
			Update("mail_status", string(mailSending)).Error
		if err != nil {
			return err
		}
		now := time.Now()
		posts := make([]Post, 0, len(rows))
		for _, row := range rows {
			posts = append(posts, row.post(now))
		}
		sort.Slice(posts, func(i, j int) bool { return posts[i].PublishedAt.Before(*posts[j].PublishedAt) })
		jobs = make([]mailJob, 0, len(posts))
		for _, post := range posts {
			to, err := owedLetters(tx, post)
			if err != nil {
				return err
			}
			jobs = append(jobs, mailJob{post: post, to: to})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return jobs, nil
}

// owed selects the subscribers from before an essay went public who have no letter for it.
func owed(tx *gorm.DB, slug string, publishedAt time.Time) *gorm.DB {
	letter := tx.Model(&letterRow{}).Select("1").
		Where("letters.kind = ? AND letters.email = subscribers.email AND letters.ref = ?", essayKind, slug)
	return tx.Model(&subscriberRow{}).Where("subscribers.created_at <= ? AND NOT EXISTS (?)", publishedAt, letter)
}

// owedLetters are the subscribers from before the essay went public who have no letter for it.
func owedLetters(tx *gorm.DB, post Post) ([]string, error) {
	var emails []string
	err := owed(tx, post.Slug, *post.PublishedAt).Order("email").Pluck("email", &emails).Error
	return emails, err
}

// finishMail records how a run left a claimed essay: sent when every subscriber from before its publication
// has a letter, or back to queued for the next run when one is still owed. The essay row is locked while this
// is decided, so no letter for it can be claimed between the check and the write.
func (s *server) finishMail(ctx context.Context, slug string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row postRow
		err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).Select("slug", "published_at").
			Where("slug = ? AND mail_status = ?", slug, string(mailSending)).Take(&row).Error
		if err != nil {
			return absentOK(err)
		}
		var first []string
		if err := owed(tx, row.Slug, row.PublishedAt).Limit(1).Pluck("email", &first).Error; err != nil {
			return err
		}
		status := mailSent
		if len(first) > 0 {
			status = mailQueued
		}
		return tx.Model(&postRow{}).Where("slug = ? AND mail_status = ?", slug, string(mailSending)).Update("mail_status", string(status)).Error
	})
}

// mailLoop runs a tick now and then every interval until ctx ends.
func (s *server) mailLoop(ctx context.Context, every time.Duration) {
	for {
		if err := s.mailTick(ctx); err != nil && ctx.Err() == nil {
			log.Printf("mail: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}
