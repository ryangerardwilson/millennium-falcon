package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func kolkata(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestNextSlot(t *testing.T) {
	loc := kolkata(t)
	c := defaultCadence()
	saturday := time.Date(2026, 11, 21, 4, 0, 0, 0, loc)
	cases := []struct {
		name  string
		after time.Time
		want  time.Time
	}{
		{"friday", time.Date(2026, 11, 20, 18, 0, 0, 0, loc), saturday},
		{"saturday 03:59", time.Date(2026, 11, 21, 3, 59, 0, 0, loc), saturday},
		{"saturday 04:00:00", saturday, saturday.AddDate(0, 0, 7)},
		{"saturday evening", time.Date(2026, 11, 21, 20, 0, 0, 0, loc), saturday.AddDate(0, 0, 7)},
	}
	for _, tc := range cases {
		got := c.next(tc.after)
		if !got.Equal(tc.want) || got.Location() != time.UTC {
			t.Fatalf("%s: got %s want %s", tc.name, got, tc.want)
		}
	}
	if got := slugBase(saturday.UTC(), loc, "One clear piece."); got != "2026-11-21-one-clear-piece" {
		t.Fatal(got)
	}
	if saturday.UTC().Day() != 20 {
		t.Fatal("test needs a slot that is the previous day in UTC")
	}
}

func TestParseCadence(t *testing.T) {
	c, err := parseCadence("3", "18:30", "Europe/London")
	if err != nil || c.Weekday != time.Wednesday || c.clock() != "18:30" || c.Zone.String() != "Europe/London" {
		t.Fatal(err, c)
	}
	if c.rule() != "Essays publish Wednesdays at 6:30 pm, Europe/London." {
		t.Fatal(c.rule())
	}
	if defaultCadence().rule() != "Essays publish Saturdays at 4:00 am, Asia/Kolkata." {
		t.Fatal(defaultCadence().rule())
	}
	bad := [][3]string{{"7", "04:00", "Asia/Kolkata"}, {"6", "25:00", "Asia/Kolkata"}, {"6", "4am", "Asia/Kolkata"}, {"6", "04:00", "Mars/Olympus"}, {"6", "04:00", ""}, {"6", "04:00", "Local"}}
	for _, b := range bad {
		if _, err := parseCadence(b[0], b[1], b[2]); err == nil {
			t.Fatal("accepted", b)
		}
	}
	if got := cadenceFrom("", "", ""); got.rule() != defaultCadence().rule() {
		t.Fatal(got.rule())
	}
	if got := cadenceFrom("1", "", ""); got.Weekday != time.Monday || got.clock() != "04:00" {
		t.Fatal(got)
	}
}

func TestWhenText(t *testing.T) {
	loc := kolkata(t)
	at := time.Date(2026, 11, 21, 4, 0, 0, 0, loc).UTC()
	if got := whenText(at, loc); got != "Saturday, 21 November 2026, 4:00 am IST" {
		t.Fatal(got)
	}
}

func TestSplitSheet(t *testing.T) {
	title, body := splitSheet("  A title  \r\n\r\nFirst paragraph.\r\n\r\n\r\nSecond *one*.\n- item\n\n")
	if title != "A title" || body != "First paragraph.\n\n\nSecond *one*.\n- item" {
		t.Fatalf("%q %q", title, body)
	}
	title, body = splitSheet("Only a title")
	if title != "Only a title" || body != "" {
		t.Fatalf("%q %q", title, body)
	}
	title, body = splitSheet("\nBody without a title")
	if title != "" || body != "Body without a title" {
		t.Fatalf("%q %q", title, body)
	}
	if joinSheet("T", "B\n\nC") != "T\nB\n\nC" {
		t.Fatal(joinSheet("T", "B\n\nC"))
	}
	if _, _, msg := readSheet("Title only\n   \n"); msg == "" {
		t.Fatal("accepted a missing body")
	}
	if _, _, msg := readSheet("\nbody"); msg == "" {
		t.Fatal("accepted a missing title")
	}
}

func TestSlugs(t *testing.T) {
	loc := kolkata(t)
	at := time.Date(2026, 11, 21, 4, 0, 0, 0, loc)
	if got := titleSlug("  Hello, World! Ça va?  "); got != "hello-world-a-va" {
		t.Fatal(got)
	}
	if got := slugBase(at, loc, "?!"); got != "2026-11-21-essay" {
		t.Fatal(got)
	}
	long := slugBase(at, loc, strings.Repeat("word ", 40))
	if len(long) > maxSlugLen || strings.HasSuffix(long, "-") || !strings.HasSuffix(long, "word") || checkSlug(long) != nil {
		t.Fatal(long)
	}
	taken := map[string]bool{"2026-11-21-a": true, "2026-11-21-a-2": true}
	if got := uniqueSlug("2026-11-21-a", taken); got != "2026-11-21-a-3" {
		t.Fatal(got)
	}
	taken = map[string]bool{long: true}
	if got := uniqueSlug(long, taken); len(got) > maxSlugLen || !strings.HasSuffix(got, "-2") || checkSlug(got) != nil {
		t.Fatal(got)
	}
	if !fitsBase("2026-11-21-a-2", "2026-11-21-a") || fitsBase("2026-11-21-ab", "2026-11-21-a") || fitsBase("2026-11-21-a-02", "2026-11-21-a") {
		t.Fatal("fitsBase")
	}
}

func TestReadingMinutes(t *testing.T) {
	if readingMinutes("") != 1 || readingMinutes(strings.Repeat("w ", 1000)) != 5 || readingMinutes(strings.Repeat("w ", 100000)) != 119 {
		t.Fatal("minutes")
	}
}

// testQueue is two public essays and three future ones on the default cadence.
func testQueue(t *testing.T) ([]queueItem, time.Time) {
	loc := kolkata(t)
	sat := func(day int) time.Time { return time.Date(2026, 11, day, 4, 0, 0, 0, loc).UTC() }
	now := time.Date(2026, 11, 15, 12, 0, 0, 0, loc)
	return []queueItem{
		{Slug: "2026-11-07-old", Title: "Old", At: sat(7)},
		{Slug: "2026-11-14-last", Title: "Last", At: sat(14)},
		{Slug: "2026-11-21-a", Title: "A", At: sat(21)},
		{Slug: "2026-11-28-b", Title: "B", At: sat(28)},
		{Slug: "2026-12-05-c", Title: "C", At: time.Date(2026, 12, 5, 4, 0, 0, 0, loc).UTC()},
	}, now
}

func changeMap(changes []slotChange) map[string]slotChange {
	out := map[string]slotChange{}
	for _, c := range changes {
		out[c.From] = c
	}
	return out
}

func TestPlanNew(t *testing.T) {
	all, now := testQueue(t)
	slot := planNew(all, nil, "Fresh start", defaultCadence(), now)
	if slot.From != "" || slot.To != "2026-12-12-fresh-start" {
		t.Fatalf("%+v", slot)
	}
	if got := planNew(all[:2], nil, "Fresh", defaultCadence(), now); got.To != "2026-11-21-fresh" {
		t.Fatalf("%+v", got)
	}
	if got := planNew(all, []string{"2026-12-12-fresh-start"}, "Fresh start", defaultCadence(), now); got.To != "2026-12-12-fresh-start-2" {
		t.Fatalf("orphan reused %+v", got)
	}
}

func TestPlanSwap(t *testing.T) {
	all, now := testQueue(t)
	c := defaultCadence()
	changes, err := planSwap(all, nil, "2026-11-28-b", -1, c, now)
	if err != nil {
		t.Fatal(err)
	}
	got := changeMap(changes)
	if len(changes) != 2 || got["2026-11-28-b"].To != "2026-11-21-b" || got["2026-11-21-a"].To != "2026-11-28-a" {
		t.Fatalf("%+v", changes)
	}
	if !got["2026-11-28-b"].At.Equal(all[2].At) || !got["2026-11-21-a"].At.Equal(all[3].At) {
		t.Fatalf("%+v", changes)
	}
	if _, err := planSwap(all, nil, "2026-11-21-a", -1, c, now); err != errNoMove {
		t.Fatal("first future essay moved up")
	}
	if _, err := planSwap(all, nil, "2026-12-05-c", 1, c, now); err != errNoMove {
		t.Fatal("last future essay moved down")
	}
	if _, err := planSwap(all, nil, "2026-11-14-last", 1, c, now); err != errNoMove {
		t.Fatal("public essay moved")
	}
}

func TestPlanDeleteFutureClosesGap(t *testing.T) {
	all, now := testQueue(t)
	changes := planDelete(all, nil, "2026-11-21-a", defaultCadence(), now)
	got := changeMap(changes)
	if len(changes) != 2 || got["2026-11-28-b"].To != "2026-11-21-b" || got["2026-12-05-c"].To != "2026-11-28-c" {
		t.Fatalf("%+v", changes)
	}
	for _, c := range changes {
		if !c.At.After(now) || strings.Contains(c.From, "old") || strings.Contains(c.From, "last") {
			t.Fatalf("moved a public essay %+v", c)
		}
	}
	if changes := planDelete(all, nil, "2026-11-14-last", defaultCadence(), now); len(changes) != 0 {
		t.Fatalf("public delete moved the queue %+v", changes)
	}
}

func TestPlanReflowMovesOnlyFuture(t *testing.T) {
	all, now := testQueue(t)
	c, err := parseCadence("3", "18:30", "Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	changes := planReflow(all, nil, c, now)
	if len(changes) != 3 {
		t.Fatalf("%+v", changes)
	}
	want := []string{"2026-11-18-a", "2026-11-25-b", "2026-12-02-c"}
	for i, change := range changes {
		if change.To != want[i] || change.At.In(c.Zone).Weekday() != time.Wednesday || change.At.In(c.Zone).Hour() != 18 {
			t.Fatalf("%+v", change)
		}
	}
	if changes := planReflow(all, nil, defaultCadence(), now); len(changes) != 0 {
		t.Fatalf("same cadence moved essays %+v", changes)
	}
}

func TestPlanRetitle(t *testing.T) {
	all, now := testQueue(t)
	c := defaultCadence()
	if changes := planRetitle(all, nil, "2026-11-14-last", "A brand new title", c, now); len(changes) != 0 {
		t.Fatalf("public slug changed %+v", changes)
	}
	changes := planRetitle(all, nil, "2026-11-28-b", "Better title", c, now)
	if len(changes) != 1 || changes[0].To != "2026-11-28-better-title" || !changes[0].At.Equal(all[3].At) {
		t.Fatalf("%+v", changes)
	}
	if changes := planRetitle(all, nil, "2026-11-28-b", "B", c, now); len(changes) != 0 {
		t.Fatalf("unchanged title renamed %+v", changes)
	}
	changes = planRetitle(all, nil, "2026-11-28-b", "Last", c, now)
	if len(changes) != 1 || changes[0].To != "2026-11-28-last" {
		t.Fatalf("%+v", changes)
	}
}

func TestQueueRows(t *testing.T) {
	loc := kolkata(t)
	now := time.Date(2026, 11, 15, 12, 0, 0, 0, loc)
	at := func(day int) *time.Time {
		v := time.Date(2026, 11, day, 4, 0, 0, 0, loc).UTC()
		return &v
	}
	posts := []Post{{Slug: "c", PublishedAt: at(28)}, {Slug: "b", PublishedAt: at(21)}, {Slug: "a", PublishedAt: at(14)}, {Slug: "z", PublishedAt: at(7)}}
	queue, out := queueRows(posts, loc, now)
	if len(queue) != 2 || queue[0].Slug != "b" || queue[0].Up || !queue[0].Down || !queue[1].Up || queue[1].Down {
		t.Fatalf("%+v", queue)
	}
	if len(out) != 2 || out[0].Slug != "a" || out[1].Slug != "z" || out[0].Up || out[0].Down {
		t.Fatalf("%+v", out)
	}
}

func TestExcerptAndDate(t *testing.T) {
	got := excerpt("# Heading\n\nFirst **bold** line\nwith a [link](https://x.y).\n\nSecond.")
	if got != "First bold line with a link." {
		t.Fatal(got)
	}
	long := excerpt(strings.Repeat("word ", 100))
	if len([]rune(long)) > 201 || !strings.HasSuffix(long, "…") {
		t.Fatal(long)
	}
	if dateText((*time.Time)(nil)) != "" {
		t.Fatal("dateText printed a word for a missing date")
	}
	at := time.Date(2026, 11, 21, 4, 0, 0, 0, kolkata(t)).UTC()
	if dateText(&at) != "November 21, 2026" {
		t.Fatal(dateText(&at))
	}
}

func TestQueueAnswerKeepsTheOldBodyAndAddsTheQueue(t *testing.T) {
	at := time.Date(2026, 11, 20, 22, 30, 0, 0, time.UTC)
	moved := Post{Slug: "2026-11-21-b", Title: "B", Body: "Words.", PublishedAt: &at, Minutes: 1}
	view := queueView{
		posts:   []Post{moved, {Slug: "2026-11-28-a", Title: "A", PublishedAt: &at}},
		cad:     defaultCadence(),
		renamed: []slotChange{{From: "2026-11-28-b", To: "2026-11-21-b", At: at}},
	}
	if view.follow("2026-11-28-b") != "2026-11-21-b" || view.follow("2026-11-28-a") != "2026-11-28-a" {
		t.Fatal("follow")
	}
	if post, ok := view.find(view.follow("2026-11-28-b")); !ok || post.Title != "B" {
		t.Fatalf("%+v %v", post, ok)
	}
	raw, err := json.Marshal(answerQueue(&moved, view))
	if err != nil {
		t.Fatal(err)
	}
	var old Post
	if json.Unmarshal(raw, &old) != nil || old.Slug != "2026-11-21-b" || old.Body != "Words." {
		t.Fatalf("an older client lost the essay: %s", raw)
	}
	var got struct {
		Posts    []Post       `json:"posts"`
		Schedule scheduleBody `json:"schedule"`
		Renamed  []renameBody `json:"renamed"`
	}
	if json.Unmarshal(raw, &got) != nil || len(got.Posts) != 2 || got.Schedule.Zone != "Asia/Kolkata" || got.Schedule.Time != "04:00" {
		t.Fatalf("%s", raw)
	}
	if len(got.Renamed) != 1 || got.Renamed[0].From != "2026-11-28-b" || got.Renamed[0].To != "2026-11-21-b" {
		t.Fatalf("%s", raw)
	}
	raw, err = json.Marshal(answerQueue(nil, queueView{cad: defaultCadence()}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"slug"`) || !strings.Contains(string(raw), `"posts":[]`) || !strings.Contains(string(raw), `"renamed":[]`) {
		t.Fatalf("delete answer %s", raw)
	}
}

func TestPageAndKeyAnswersOmitAListTheyCouldNotRead(t *testing.T) {
	page := Page{Slug: "guide", Title: "Guide", Body: "b"}
	raw, _ := json.Marshal(pageAnswer{Page: &page})
	if !strings.Contains(string(raw), `"slug":"guide"`) || strings.Contains(string(raw), `"pages"`) {
		t.Fatalf("%s", raw)
	}
	none := []Page{}
	raw, _ = json.Marshal(pageAnswer{Pages: &none})
	if string(raw) != `{"pages":[]}` {
		t.Fatalf("%s", raw)
	}
	keys := []keyBody{{ID: 2, Name: "laptop", Prefix: "rgw_abc"}}
	raw, _ = json.Marshal(keyAnswer{keyBody: &keyBody{ID: 3, Name: "new", Token: "rgw_secret"}, Keys: &keys})
	if !strings.Contains(string(raw), `"token":"rgw_secret"`) || !strings.Contains(string(raw), `"keys":[{"id":2`) {
		t.Fatalf("%s", raw)
	}
}
