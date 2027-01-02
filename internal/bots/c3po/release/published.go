package release

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

// PublishedMarker records that at least one article was published for DateKey.
type PublishedMarker struct {
	DateKey     string `json:"date_key"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Status      string `json:"status"`
	PublishedAt string `json:"published_at"`
}

// RunDir returns ~/.mf/state/c3po/runs/<dateKey>.
func RunDir(layout paths.Layout, dateKey string) string {
	return filepath.Join(layout.StateDir(), "c3po", "runs", dateKey)
}

// PublishedMarkerPath returns ~/.mf/state/c3po/runs/<dateKey>/published.json.
func PublishedMarkerPath(layout paths.Layout, dateKey string) string {
	return filepath.Join(RunDir(layout, dateKey), "published.json")
}

// ReadPublishedMarker loads the local published marker for dateKey if present
// and valid with status "published".
func ReadPublishedMarker(layout paths.Layout, dateKey string) (PublishedMarker, bool) {
	raw, err := os.ReadFile(PublishedMarkerPath(layout, dateKey))
	if err != nil {
		return PublishedMarker{}, false
	}
	var m PublishedMarker
	if err := json.Unmarshal(raw, &m); err != nil {
		return PublishedMarker{}, false
	}
	if !strings.EqualFold(strings.TrimSpace(m.Status), string(StatusPublished)) {
		return PublishedMarker{}, false
	}
	return m, true
}

// WritePublishedMarker atomically records a published post for dateKey.
func WritePublishedMarker(layout paths.Layout, m PublishedMarker) error {
	path := PublishedMarkerPath(layout, m.DateKey)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if strings.TrimSpace(m.PublishedAt) == "" {
		m.PublishedAt = time.Now().UTC().Format(time.RFC3339)
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// checkAlreadyPublished returns a skip RunResult when at least one post is
// already published for dateKey (checked locally first, then via Publisher).
func (p *Pipeline) checkAlreadyPublished(dateKey string) (RunResult, bool) {
	runDir := RunDir(p.Layout, dateKey)
	if m, ok := ReadPublishedMarker(p.Layout, dateKey); ok {
		return alreadyPublishedResult(dateKey, runDir, m.Slug, m.Title), true
	}
	if p.Publisher == nil {
		return RunResult{}, false
	}
	pub, ok, err := p.Publisher.PublishedForDate(dateKey)
	if err != nil || !ok {
		return RunResult{}, false
	}
	_ = WritePublishedMarker(p.Layout, PublishedMarker{
		DateKey: dateKey,
		Slug:    pub.Slug,
		Title:   pub.Title,
		Status:  pub.Status,
	})
	return alreadyPublishedResult(dateKey, runDir, pub.Slug, pub.Title), true
}

func alreadyPublishedResult(dateKey, runDir, slug, title string) RunResult {
	reason := fmt.Sprintf("already published for %s", dateKey)
	if strings.TrimSpace(slug) != "" {
		reason = fmt.Sprintf("already published for %s (%s)", dateKey, slug)
	}
	return RunResult{
		DateKey:     dateKey,
		Decision:    "skip",
		Reason:      reason,
		ArtifactDir: runDir,
		Slug:        slug,
		Title:       title,
		Status:      string(StatusPublished),
	}
}
