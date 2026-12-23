package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestWelcomeAndEssayLetters(t *testing.T) {
	subject, body := welcomeLetter("https://ryangerardwilson.com", "a@b.co")
	if subject != "You are in" {
		t.Fatal(subject)
	}
	if !strings.Contains(body, "https://ryangerardwilson.com/essays") || !strings.Contains(body, "email=a%40b.co") {
		t.Fatal(body)
	}
	signed := signLetter(body)
	if !strings.Contains(signed, "-- \nBest regards,") || !strings.Contains(signed, mailFrom) {
		t.Fatal(signed)
	}
	if signLetter(signed) != signed {
		t.Fatal("signed twice")
	}
	post := Post{Slug: "2026-11-21-one-clear-piece", Title: "One clear piece", Body: "Hello there."}
	subject, body = essayLetter("https://ryangerardwilson.com", post, "a@b.co")
	if subject != post.Title || !strings.Contains(body, "Hello there.") || !strings.Contains(body, "/essays/2026-11-21-one-clear-piece") {
		t.Fatal(body)
	}
	if strings.Contains(body, "someone-else@") {
		t.Fatal(body)
	}
}

func TestPlainLetterStripsHeaderBreaks(t *testing.T) {
	raw := string(plainLetter(senderAddress(), "a@b.co", "Hello\r\nBcc: x@y.z", "Line\nTwo"))
	if strings.Contains(raw, "\r\nBcc:") || !strings.Contains(raw, "Subject: Hello") {
		t.Fatal(raw)
	}
	if !strings.Contains(raw, "From: \"Ryan Gerard Wilson\" <"+mailFrom+">") && !strings.Contains(raw, "From: Ryan Gerard Wilson <"+mailFrom+">") {
		t.Fatal(raw)
	}
	if !strings.Contains(raw, "Line\r\nTwo") {
		t.Fatal(raw)
	}
}

func TestGmailSendUsesRefreshToken(t *testing.T) {
	var tokenForm url.Values
	var rawLetter string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			body, _ := io.ReadAll(r.Body)
			tokenForm, _ = url.ParseQuery(string(body))
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"access_token":"access-token","expires_in":3600}`)
		case "/send":
			if r.Header.Get("Authorization") != "Bearer access-token" {
				t.Fatal("missing bearer")
			}
			var payload struct {
				Raw string `json:"raw"`
			}
			if json.NewDecoder(r.Body).Decode(&payload) != nil {
				t.Fatal("payload")
			}
			decoded, err := base64.RawURLEncoding.DecodeString(payload.Raw)
			if err != nil {
				t.Fatal(err)
			}
			rawLetter = string(decoded)
			io.WriteString(w, `{"id":"m1"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	account := gmailAccount{
		ClientID: "client", Secret: "secret", Refresh: "refresh",
		TokenURL: srv.URL + "/token", SendURL: srv.URL + "/send", HTTP: srv.Client(),
	}
	if err := account.send(context.Background(), "a@b.co", "You are in", "Hello"); err != nil {
		t.Fatal(err)
	}
	if tokenForm.Get("grant_type") != "refresh_token" || tokenForm.Get("refresh_token") != "refresh" || tokenForm.Get("client_id") != "client" {
		t.Fatal(tokenForm.Encode())
	}
	if !strings.Contains(rawLetter, "To: a@b.co") || !strings.Contains(rawLetter, "Hello") {
		t.Fatal(rawLetter)
	}
}

func TestGmailSendRejectsFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			io.WriteString(w, `{"access_token":"access-token"}`)
			return
		}
		http.Error(w, "no", http.StatusForbidden)
	}))
	defer srv.Close()
	account := gmailAccount{
		ClientID: "client", Secret: "secret", Refresh: "refresh",
		TokenURL: srv.URL + "/token", SendURL: srv.URL + "/send", HTTP: srv.Client(),
	}
	if err := account.send(context.Background(), "a@b.co", "Hi", "Hello"); err == nil {
		t.Fatal("accepted a refused send")
	}
}

// fakeMail is the Postgres side of a mail run in memory. owed is who each essay goes to, letters are the
// recorded letters, and locked is true while the claim holds the queue lock.
type fakeMail struct {
	posts   []Post
	owed    map[string][]string
	status  map[string]mailStatus
	letters map[string]bool
	locked  bool
	claims  int
}

func newFakeMail(posts []Post, to ...string) *fakeMail {
	f := &fakeMail{posts: posts, owed: map[string][]string{}, status: map[string]mailStatus{}, letters: map[string]bool{}}
	for _, post := range posts {
		f.owed[post.Slug] = to
		f.status[post.Slug] = mailQueued
	}
	return f
}

func (f *fakeMail) claimDue(context.Context) ([]mailJob, error) {
	f.locked = true
	defer func() { f.locked = false }()
	f.claims++
	var jobs []mailJob
	for _, post := range f.posts {
		if f.status[post.Slug] == mailSent {
			continue
		}
		f.status[post.Slug] = mailSending
		job := mailJob{post: post}
		for _, email := range f.owed[post.Slug] {
			if !f.letters[email+" "+post.Slug] {
				job.to = append(job.to, email)
			}
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

func (f *fakeMail) claimLetter(_ context.Context, email, slug string) (bool, error) {
	if f.letters[email+" "+slug] || f.status[slug] != mailSending {
		return false, nil
	}
	f.letters[email+" "+slug] = true
	return true, nil
}

func (f *fakeMail) dropLetter(_ context.Context, email, slug string) error {
	delete(f.letters, email+" "+slug)
	return nil
}

func (f *fakeMail) finishMail(_ context.Context, slug string) error {
	if f.status[slug] != mailSending {
		return nil
	}
	f.status[slug] = mailSent
	for _, email := range f.owed[slug] {
		if !f.letters[email+" "+slug] {
			f.status[slug] = mailQueued
		}
	}
	return nil
}

// fakeSend records each letter. refuse names addresses Gmail turns down; crash panics on that address.
type fakeSend struct {
	store  *fakeMail
	sent   []string
	refuse map[string]bool
	crash  string
	t      *testing.T
}

func (s *fakeSend) send(_ context.Context, to, subject, _ string) error {
	if s.store.locked {
		s.t.Fatal("a letter went out while the queue lock was held")
	}
	if to == s.crash {
		panic("the server died mid-send")
	}
	if s.refuse[to] {
		return errMail
	}
	s.sent = append(s.sent, to+" "+subject)
	return nil
}

func dueEssays(t *testing.T) []Post {
	t.Helper()
	at := time.Now().Add(-time.Hour)
	return []Post{{Slug: "2026-11-21-one", Title: "One", Body: "b", PublishedAt: &at}, {Slug: "2026-11-21-two", Title: "Two", Body: "b", PublishedAt: &at}}
}

func TestMailRunSendsAfterTheClaimAndMarksSent(t *testing.T) {
	store := newFakeMail(dueEssays(t), "a@b.co", "c@d.co")
	send := &fakeSend{store: store, t: t}
	if err := runMail(context.Background(), store, send.send, "https://ryangerardwilson.com"); err != nil {
		t.Fatal(err)
	}
	if store.claims != 1 || len(send.sent) != 4 {
		t.Fatalf("claims %d sent %v", store.claims, send.sent)
	}
	for slug, status := range store.status {
		if status != mailSent {
			t.Fatalf("%s is %s", slug, status)
		}
	}
	if err := runMail(context.Background(), store, send.send, "https://ryangerardwilson.com"); err != nil || len(send.sent) != 4 {
		t.Fatalf("a second run sent again: %v %v", err, send.sent)
	}
}

func TestMailRunQueuesARefusedLetterAgain(t *testing.T) {
	store := newFakeMail(dueEssays(t)[:1], "a@b.co", "c@d.co")
	send := &fakeSend{store: store, t: t, refuse: map[string]bool{"c@d.co": true}}
	if err := runMail(context.Background(), store, send.send, "https://ryangerardwilson.com"); err != errMail {
		t.Fatalf("got %v", err)
	}
	if store.status["2026-11-21-one"] != mailQueued || store.letters["c@d.co 2026-11-21-one"] {
		t.Fatalf("status %s letters %v", store.status["2026-11-21-one"], store.letters)
	}
	send.refuse = nil
	if err := runMail(context.Background(), store, send.send, "https://ryangerardwilson.com"); err != nil {
		t.Fatal(err)
	}
	if store.status["2026-11-21-one"] != mailSent || strings.Join(send.sent, ",") != "a@b.co One,c@d.co One" {
		t.Fatalf("status %s sent %v", store.status["2026-11-21-one"], send.sent)
	}
}

func TestMailRunAfterACrashSendsNobodyTwice(t *testing.T) {
	store := newFakeMail(dueEssays(t)[:1], "a@b.co", "c@d.co", "e@f.co")
	send := &fakeSend{store: store, t: t, crash: "c@d.co"}
	func() {
		defer func() { _ = recover() }()
		_ = runMail(context.Background(), store, send.send, "https://ryangerardwilson.com")
	}()
	if store.status["2026-11-21-one"] != mailSending {
		t.Fatalf("status %s", store.status["2026-11-21-one"])
	}
	send.crash = ""
	if err := runMail(context.Background(), store, send.send, "https://ryangerardwilson.com"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(send.sent, ",") != "a@b.co One,e@f.co One" || store.status["2026-11-21-one"] != mailSent {
		t.Fatalf("status %s sent %v", store.status["2026-11-21-one"], send.sent)
	}
}

func TestMailLoopSurvivesTickAndStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		(&server{}).mailLoop(ctx, time.Millisecond)
		close(done)
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("mail loop did not stop")
	}
}
