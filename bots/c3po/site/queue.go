package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	_ "time/tzdata"
)

const (
	maxSlugLen     = 80
	defaultWeekday = time.Saturday
	defaultClock   = "04:00"
	defaultZone    = "Asia/Kolkata"
	wordsPerMinute = 200
)

var (
	errNoMove = errors.New("that essay cannot move that way")
	siteZone  atomic.Pointer[time.Location]
)

// cadence is the weekly publishing slot.
type cadence struct {
	Weekday time.Weekday
	Hour    int
	Minute  int
	Zone    *time.Location
}

// queueItem is the part of an essay the queue plans with.
type queueItem struct {
	Slug  string
	Title string
	At    time.Time
}

// slotChange moves one future essay. From is empty for a new essay.
type slotChange struct {
	From string
	To   string
	At   time.Time
}

func defaultCadence() cadence {
	c, _ := parseCadence(strconv.Itoa(int(defaultWeekday)), defaultClock, defaultZone)
	return c
}

func parseCadence(weekday, clock, zone string) (cadence, error) {
	day, err := strconv.Atoi(strings.TrimSpace(weekday))
	if err != nil || day < 0 || day > 6 {
		return cadence{}, errors.New("pick a weekday")
	}
	at, err := time.Parse("15:04", strings.TrimSpace(clock))
	if err != nil {
		return cadence{}, errors.New("time must be HH:MM")
	}
	zone = strings.TrimSpace(zone)
	if zone == "" || zone == "Local" {
		return cadence{}, errors.New("that time zone is not known")
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return cadence{}, errors.New("that time zone is not known")
	}
	return cadence{Weekday: time.Weekday(day), Hour: at.Hour(), Minute: at.Minute(), Zone: loc}, nil
}

// cadenceFrom reads stored settings and falls back to the default for each missing or bad key.
func cadenceFrom(weekday, clock, zone string) cadence {
	def := defaultCadence()
	if strings.TrimSpace(weekday) == "" {
		weekday = strconv.Itoa(int(def.Weekday))
	}
	if strings.TrimSpace(clock) == "" {
		clock = defaultClock
	}
	if strings.TrimSpace(zone) == "" {
		zone = defaultZone
	}
	c, err := parseCadence(weekday, clock, zone)
	if err != nil {
		return def
	}
	return c
}

func (c cadence) clock() string {
	return fmt.Sprintf("%02d:%02d", c.Hour, c.Minute)
}

// rule is the one sentence shown above the queue.
func (c cadence) rule() string {
	at := time.Date(2000, 1, 1, c.Hour, c.Minute, 0, 0, time.UTC)
	return fmt.Sprintf("Essays publish %ss at %s, %s.", c.Weekday, at.Format("3:04 pm"), c.Zone)
}

// next is the first cadence instant strictly after t.
func (c cadence) next(t time.Time) time.Time {
	local := t.In(c.Zone)
	days := (int(c.Weekday) - int(local.Weekday()) + 7) % 7
	slot := time.Date(local.Year(), local.Month(), local.Day()+days, c.Hour, c.Minute, 0, 0, c.Zone)
	for !slot.After(t) {
		days += 7
		slot = time.Date(local.Year(), local.Month(), local.Day()+days, c.Hour, c.Minute, 0, 0, c.Zone)
	}
	return slot.UTC()
}

func whenText(t time.Time, loc *time.Location) string {
	return t.In(loc).Format("Monday, 2 January 2006, 3:04 pm MST")
}

// displayZone is the configured zone for public dates.
func displayZone() *time.Location {
	if loc := siteZone.Load(); loc != nil {
		return loc
	}
	return defaultCadence().Zone
}

// splitSheet reads the writer's document: the first line is the title, the rest is the body.
func splitSheet(doc string) (string, string) {
	doc = strings.ReplaceAll(doc, "\r\n", "\n")
	title, body, _ := strings.Cut(doc, "\n")
	return strings.TrimSpace(title), strings.TrimSpace(body)
}

func joinSheet(title, body string) string {
	if title == "" && body == "" {
		return ""
	}
	return title + "\n" + body
}

func readingMinutes(body string) int {
	words := len(strings.Fields(body))
	return min(max((words+wordsPerMinute/2)/wordsPerMinute, 1), 119)
}

func titleSlug(title string) string {
	var b strings.Builder
	hyphen := false
	for _, r := range strings.ToLower(title) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			hyphen = false
			continue
		}
		if !hyphen && b.Len() > 0 {
			b.WriteByte('-')
			hyphen = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// cutSlug caps a slug, cutting on a hyphen after the date when it can.
func cutSlug(slug string, limit int) string {
	if len(slug) <= limit {
		return slug
	}
	if slug[limit] == '-' {
		return strings.Trim(slug[:limit], "-")
	}
	cut := slug[:limit]
	if i := strings.LastIndex(cut, "-"); i > len("2006-01-02") {
		cut = cut[:i]
	}
	return strings.Trim(cut, "-")
}

// slugBase is the local publish date and the title, before any suffix.
func slugBase(at time.Time, loc *time.Location, title string) string {
	words := titleSlug(title)
	if words == "" {
		words = "essay"
	}
	return cutSlug(at.In(loc).Format("2006-01-02")+"-"+words, maxSlugLen)
}

func uniqueSlug(base string, taken map[string]bool) string {
	if !taken[base] {
		return base
	}
	for n := 2; ; n++ {
		suffix := "-" + strconv.Itoa(n)
		slug := cutSlug(base, maxSlugLen-len(suffix)) + suffix
		if !taken[slug] {
			return slug
		}
	}
}

// fitsBase reports whether slug is base or base with a numeric suffix.
func fitsBase(slug, base string) bool {
	if slug == base {
		return true
	}
	rest, ok := strings.CutPrefix(slug, base+"-")
	if !ok || rest == "" || rest[0] == '0' {
		return false
	}
	_, err := strconv.Atoi(rest)
	return err == nil
}

// splitQueue sorts essays and splits them into public (published_at <= now) and future.
func splitQueue(all []queueItem, now time.Time) ([]queueItem, []queueItem) {
	sorted := append([]queueItem{}, all...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if !sorted[i].At.Equal(sorted[j].At) {
			return sorted[i].At.Before(sorted[j].At)
		}
		return sorted[i].Slug < sorted[j].Slug
	})
	var public, future []queueItem
	for _, item := range sorted {
		if item.At.After(now) {
			future = append(future, item)
		} else {
			public = append(public, item)
		}
	}
	return public, future
}

// settle names the future essays whose time or title changed. before and after pair up by index;
// an extra item in after is a new essay. Untouched essays, public essays, and orphans stay reserved.
func settle(public, before, after []queueItem, reserved []string, loc *time.Location) []slotChange {
	taken := map[string]bool{}
	for _, item := range public {
		taken[item.Slug] = true
	}
	for _, slug := range reserved {
		taken[slug] = true
	}
	dirty := make([]bool, len(after))
	for i, item := range after {
		dirty[i] = i >= len(before) || item.Slug == "" || !before[i].At.Equal(item.At) || before[i].Title != item.Title
		if !dirty[i] {
			taken[item.Slug] = true
		}
	}
	slugs := make([]string, len(after))
	for i, item := range after {
		if dirty[i] && item.Slug != "" && !taken[item.Slug] && fitsBase(item.Slug, slugBase(item.At, loc, item.Title)) {
			slugs[i] = item.Slug
			taken[item.Slug] = true
		}
	}
	var changes []slotChange
	for i, item := range after {
		if !dirty[i] {
			continue
		}
		if slugs[i] == "" {
			slugs[i] = uniqueSlug(slugBase(item.At, loc, item.Title), taken)
			taken[slugs[i]] = true
		}
		changes = append(changes, slotChange{From: item.Slug, To: slugs[i], At: item.At.UTC()})
	}
	return changes
}

// layOut puts future essays, in order, on successive slots from the next one after now.
func layOut(future []queueItem, c cadence, now time.Time) []queueItem {
	out := make([]queueItem, len(future))
	at := now
	for i, item := range future {
		at = c.next(at)
		item.At = at
		out[i] = item
	}
	return out
}

// planReflow re-lays the future queue on the cadence. Public essays do not move.
func planReflow(all []queueItem, reserved []string, c cadence, now time.Time) []slotChange {
	public, future := splitQueue(all, now)
	return settle(public, future, layOut(future, c, now), reserved, c.Zone)
}

// planDelete drops one essay. A future delete closes the gap; a public delete moves nothing.
func planDelete(all []queueItem, reserved []string, slug string, c cadence, now time.Time) []slotChange {
	var rest []queueItem
	gone := false
	for _, item := range all {
		if item.Slug == slug {
			gone = item.At.After(now)
			continue
		}
		rest = append(rest, item)
	}
	if !gone {
		return nil
	}
	return planReflow(rest, reserved, c, now)
}

// planSwap trades slots with the neighbour before (step -1) or after (step 1).
func planSwap(all []queueItem, reserved []string, slug string, step int, c cadence, now time.Time) ([]slotChange, error) {
	public, future := splitQueue(all, now)
	i := indexOf(future, slug)
	j := i + step
	if i < 0 || j < 0 || j >= len(future) {
		return nil, errNoMove
	}
	after := append([]queueItem{}, future...)
	after[i].At, after[j].At = future[j].At, future[i].At
	return settle(public, future, after, reserved, c.Zone), nil
}

// planRetitle renames a future essay after a title change. A public essay keeps its slug.
func planRetitle(all []queueItem, reserved []string, slug, title string, c cadence, now time.Time) []slotChange {
	public, future := splitQueue(all, now)
	i := indexOf(future, slug)
	if i < 0 {
		return nil
	}
	after := append([]queueItem{}, future...)
	after[i].Title = title
	return settle(public, future, after, reserved, c.Zone)
}

// planNew places a new essay on the next slot after now and after every future essay.
func planNew(all []queueItem, reserved []string, title string, c cadence, now time.Time) slotChange {
	public, future := splitQueue(all, now)
	after := now
	if len(future) > 0 {
		after = future[len(future)-1].At
	}
	changes := settle(public, future, append(append([]queueItem{}, future...), queueItem{Title: title, At: c.next(after)}), reserved, c.Zone)
	return changes[len(changes)-1]
}

func indexOf(items []queueItem, slug string) int {
	for i, item := range items {
		if item.Slug == slug {
			return i
		}
	}
	return -1
}
