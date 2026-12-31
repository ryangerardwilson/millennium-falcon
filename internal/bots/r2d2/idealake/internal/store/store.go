// Package store keeps idealake topics and ideas in the c3po database tables
// idealake_topic and idealake_idea through internal/core/orm (DA-1..DA-3).
package store

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/idealake/internal/lake"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/internal/sqlxdb"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

const maxIdeasLimit = 10000

// SQL is a lake.Store. Now stamps a new topic.
type SQL struct {
	Now func() time.Time
}

type topicRow struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string `gorm:"column:name;not null;uniqueIndex"`
	CreatedAt int64  `gorm:"column:created_at;not null"`
}

func (topicRow) TableName() string { return "idealake_topic" }

type ideaDBRow struct {
	ID        int64   `gorm:"column:id;primaryKey"`
	TopicID   int64   `gorm:"column:topic_id;not null"`
	Text      string  `gorm:"column:text;not null"`
	CreatedAt int64   `gorm:"column:created_at;not null"`
	Model     *string `gorm:"column:model"`
	Embedding *string `gorm:"column:embedding"`
}

func (ideaDBRow) TableName() string { return "idealake_idea" }

// Ideas loads every idea with its topic name, in id order.
func (s SQL) Ideas() ([]lake.Idea, error) {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return nil, fmt.Errorf("idealake: %s", err)
	}
	defer func() { _ = orm.Close(db) }()

	var topics []topicRow
	if err := db.Limit(maxIdeasLimit).Find(&topics).Error; err != nil {
		return nil, fmt.Errorf("idealake: %s", err)
	}
	topicName := make(map[int64]string, len(topics))
	for _, t := range topics {
		topicName[t.ID] = t.Name
	}

	var rows []ideaDBRow
	if err := db.Clauses(orm.OrderAsc("id")).Limit(maxIdeasLimit).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("idealake: %s", err)
	}
	ideas := make([]lake.Idea, 0, len(rows))
	for _, row := range rows {
		idea := lake.Idea{
			ID:      strconv.FormatInt(row.ID, 10),
			Topic:   topicName[row.TopicID],
			Text:    row.Text,
			Created: time.Unix(row.CreatedAt, 0).UTC().Format(time.RFC3339),
		}
		if row.Model != nil && row.Embedding != nil {
			idea.Model = *row.Model
			if err := json.Unmarshal([]byte(*row.Embedding), &idea.Embedding); err != nil {
				return nil, fmt.Errorf("idealake: idea %d", row.ID)
			}
		}
		ideas = append(ideas, idea)
	}
	return ideas, nil
}

// Delete removes one idea. A non-numeric id removes nothing.
func (s SQL) Delete(id string) error {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil
	}
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return fmt.Errorf("idealake: %s", err)
	}
	defer func() { _ = orm.Close(db) }()
	if err := db.Clauses(orm.Eq("id", n)).Delete(&ideaDBRow{}).Error; err != nil {
		return fmt.Errorf("idealake: %s", err)
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

// SaveNew stores new ideas and their topic in one transaction.
func (s SQL) SaveNew(ideas []lake.Idea) error {
	if len(ideas) == 0 {
		return nil
	}
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return fmt.Errorf("idealake: %s", err)
	}
	defer func() { _ = orm.Close(db) }()
	if err := db.Transaction(func(tx *gorm.DB) error {
		now := s.Now().UTC().Unix()
		for _, idea := range ideas {
			idNum, err := strconv.ParseInt(idea.ID, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid idea id %q: %w", idea.ID, err)
			}
			created, err := time.Parse(time.RFC3339, idea.Created)
			if err != nil {
				return err
			}
			top := topicRow{Name: idea.Topic, CreatedAt: now}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&top).Error; err != nil {
				return err
			}
			var found topicRow
			if err := tx.Clauses(orm.Eq("name", idea.Topic)).First(&found).Error; err != nil {
				return err
			}
			rec := ideaDBRow{
				ID:        idNum,
				TopicID:   found.ID,
				Text:      idea.Text,
				CreatedAt: created.Unix(),
			}
			if idea.Embedding != nil {
				raw, err := json.Marshal(idea.Embedding)
				if err != nil {
					return err
				}
				m := idea.Model
				e := string(raw)
				rec.Model = &m
				rec.Embedding = &e
			}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("idealake: %s", err)
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

// LastIssued is the idea id sequence, which keeps the highest id ever issued.
func (s SQL) LastIssued() (int, error) {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return 0, fmt.Errorf("idealake: %s", err)
	}
	defer func() { _ = orm.Close(db) }()
	var row struct {
		Seq int `gorm:"column:seq"`
	}
	if err := db.Table("sqlite_sequence").
		Select("seq").
		Clauses(orm.Eq("name", "idealake_idea")).
		Limit(1).
		Scan(&row).Error; err != nil {
		return 0, fmt.Errorf("idealake: %s", err)
	}
	return row.Seq, nil
}

// EnsureTopic stores topic when it is missing.
func (s SQL) EnsureTopic(topic string) error {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return fmt.Errorf("idealake: %s", err)
	}
	defer func() { _ = orm.Close(db) }()
	top := topicRow{Name: topic, CreatedAt: s.Now().UTC().Unix()}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&top).Error; err != nil {
		return fmt.Errorf("idealake: %s", err)
	}
	_ = sqlxdb.MarkChanged()
	return nil
}

// TopicNames lists every topic name.
func (s SQL) TopicNames() ([]string, error) {
	db, err := sqlxdb.OpenORM()
	if err != nil {
		return nil, fmt.Errorf("idealake: %s", err)
	}
	defer func() { _ = orm.Close(db) }()
	var rows []topicRow
	if err := db.Select("name").Clauses(orm.OrderAsc("name")).Limit(maxIdeasLimit).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("idealake: %s", err)
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}
	return names, nil
}
