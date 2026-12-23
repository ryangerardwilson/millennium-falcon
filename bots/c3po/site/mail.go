package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
)

const (
	mailFrom       = "ryan@wilsonfamilyoffice.in"
	googleTokenURL = "https://oauth2.googleapis.com/token"
	gmailSendURL   = "https://gmail.googleapis.com/gmail/v1/users/me/messages/send"
	mailSignature  = `Best regards,

Ryan

**********************************************
+91-9958467951 (WhatsApp)
ryan@wilsonfamilyoffice.in
https://ryangerardwilson.com
https://github.com/ryangerardwilson
https://x.com/ryan_improvises
https://www.linkedin.com/in/ryangerardwilson
**********************************************`
)

var (
	errMail  = errors.New("could not send the letter")
	mailHTTP = &http.Client{Timeout: 20 * time.Second}
)

type gmailAccount struct {
	ClientID string
	Secret   string
	Refresh  string
	TokenURL string
	SendURL  string
	HTTP     *http.Client
}

func (s *server) deliver(ctx context.Context, to, subject, body string) error {
	if strings.TrimSpace(s.cfg.GmailID) == "" || strings.TrimSpace(s.cfg.GmailSecret) == "" || strings.TrimSpace(s.cfg.GmailRefresh) == "" {
		return errMail
	}
	account := gmailAccount{
		ClientID: s.cfg.GmailID,
		Secret:   s.cfg.GmailSecret,
		Refresh:  s.cfg.GmailRefresh,
		TokenURL: googleTokenURL,
		SendURL:  gmailSendURL,
		HTTP:     mailHTTP,
	}
	return account.send(ctx, to, subject, signLetter(body))
}

func (s *server) sendWelcome(ctx context.Context, email string) error {
	subject, body := welcomeLetter(s.cfg.Origin, email)
	return s.deliver(ctx, email, subject, body)
}

// mailStatus is where an essay is in being mailed: queued until it is public and a run claims it, sending
// while a run mails it, and sent once every subscriber from before its publication has a letter. A run that
// leaves a letter owed puts the essay back to queued; a run that dies leaves it sending, and the next run
// claims it again.
type mailStatus string

const (
	mailQueued  mailStatus = "queued"
	mailSending mailStatus = "sending"
	mailSent    mailStatus = "sent"
)

// mailJob is one claimed essay and the subscribers it still owes a letter.
type mailJob struct {
	post Post
	to   []string
}

// mailStore is the Postgres side of a mail run. The server is the store; tests use a fake.
type mailStore interface {
	claimDue(ctx context.Context) ([]mailJob, error)
	claimLetter(ctx context.Context, email, slug string) (bool, error)
	dropLetter(ctx context.Context, email, slug string) error
	finishMail(ctx context.Context, slug string) error
}

// sendFunc sends one letter. The server's is deliver, through Gmail.
type sendFunc func(ctx context.Context, to, subject, body string) error

// runMail claims the due essays in one short transaction, sends their letters with no lock held, and then
// records how each essay ended.
func runMail(ctx context.Context, store mailStore, send sendFunc, origin string) error {
	jobs, err := store.claimDue(ctx)
	if err != nil {
		return err
	}
	var first error
	for _, job := range jobs {
		err := sendLetters(ctx, store, send, origin, job)
		if done := store.finishMail(ctx, job.post.Slug); err == nil {
			err = done
		}
		if err != nil && first == nil {
			first = err
		}
	}
	return first
}

// sendLetters mails one claimed essay. Each letter is recorded before it is sent, and the record is dropped
// when Gmail refuses it, so a retried run mails each subscriber at most once.
func sendLetters(ctx context.Context, store mailStore, send sendFunc, origin string, job mailJob) error {
	failed := false
	for _, email := range job.to {
		claimed, err := store.claimLetter(ctx, email, job.post.Slug)
		if err != nil {
			return err
		}
		if !claimed {
			continue
		}
		subject, body := essayLetter(origin, job.post, email)
		if err := send(ctx, email, subject, body); err != nil {
			failed = true
			if err := store.dropLetter(ctx, email, job.post.Slug); err != nil {
				return err
			}
		}
	}
	if failed {
		return errMail
	}
	return nil
}

func welcomeLetter(origin, email string) (string, string) {
	return "You are in", "You are in.\n\nI write when there is one true thing to say. The essays are at " + origin + "/essays.\n\nTo leave the list, open " + unsubscribeLink(origin, email) + " and confirm this address.\n"
}

func essayLetter(origin string, post Post, email string) (string, string) {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", strings.TrimSpace(post.Title))
	if strings.TrimSpace(post.Body) != "" {
		fmt.Fprintf(&b, "%s\n\n", strings.TrimSpace(post.Body))
	}
	fmt.Fprintf(&b, "%s/essays/%s\n\nTo leave the list, open %s and confirm this address.\n", origin, post.Slug, unsubscribeLink(origin, email))
	return strings.TrimSpace(post.Title), b.String()
}

func unsubscribeLink(origin, email string) string {
	return origin + "/unsubscribe?email=" + url.QueryEscape(email)
}

func signLetter(body string) string {
	body = strings.TrimRight(body, " \t\r\n")
	block := "-- \n" + strings.TrimSpace(mailSignature)
	if strings.HasSuffix(body, block) {
		return body
	}
	return body + "\n\n" + block
}

func senderAddress() string {
	return (&mail.Address{Name: "Ryan Gerard Wilson", Address: mailFrom}).String()
}

func plainLetter(from, to, subject, body string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", to)
	fmt.Fprintf(&b, "Subject: %s\r\n", headerLine(subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(strings.ReplaceAll(body, "\n", "\r\n"))
	return []byte(b.String())
}

func headerLine(value string) string {
	return strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' {
			return -1
		}
		return r
	}, strings.TrimSpace(value))
}

func (g gmailAccount) send(ctx context.Context, to, subject, body string) error {
	if g.HTTP == nil || strings.TrimSpace(g.ClientID) == "" || strings.TrimSpace(g.Secret) == "" || strings.TrimSpace(g.Refresh) == "" {
		return errMail
	}
	access, err := g.accessToken(ctx)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(struct {
		Raw string `json:"raw"`
	}{Raw: base64.RawURLEncoding.EncodeToString(plainLetter(senderAddress(), to, subject, body))})
	if err != nil {
		return errMail
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.SendURL, bytes.NewReader(payload))
	if err != nil {
		return errMail
	}
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.HTTP.Do(req)
	if err != nil {
		return errMail
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %d", errMail, resp.StatusCode)
	}
	return nil
}

func (g gmailAccount) accessToken(ctx context.Context) (string, error) {
	form := url.Values{}
	form.Set("client_id", g.ClientID)
	form.Set("client_secret", g.Secret)
	form.Set("refresh_token", g.Refresh)
	form.Set("grant_type", "refresh_token")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", errMail
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := g.HTTP.Do(req)
	if err != nil {
		return "", errMail
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || resp.StatusCode != http.StatusOK {
		return "", errMail
	}
	var out struct {
		Access string `json:"access_token"`
	}
	if json.Unmarshal(raw, &out) != nil || out.Access == "" {
		return "", errMail
	}
	return out.Access, nil
}
