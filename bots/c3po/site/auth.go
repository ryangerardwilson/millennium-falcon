package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func sealSession(secret, email, csrf string, exp int64) string {
	raw := fmt.Sprintf("v1|%s|%d|%s", email, exp, csrf)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(raw))
	return raw + "|" + hex.EncodeToString(mac.Sum(nil))
}

func openSession(secret, token string, now int64) (string, string, bool) {
	parts := strings.Split(token, "|")
	if len(parts) != 5 || parts[0] != "v1" {
		return "", "", false
	}
	raw := strings.Join(parts[:4], "|")
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(raw))
	sum, err := hex.DecodeString(parts[4])
	if err != nil || !hmac.Equal(sum, mac.Sum(nil)) {
		return "", "", false
	}
	exp, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || now > exp || !strings.EqualFold(parts[1], adminEmail) {
		return "", "", false
	}
	return parts[1], parts[3], true
}

func (s *server) setCookie(w http.ResponseWriter, name, value string, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cfg.Secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(ttl.Seconds()),
		Expires:  time.Now().Add(ttl),
	})
}

func (s *server) clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cfg.Secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (s *server) readSession(r *http.Request) (string, string, bool) {
	cookie, err := r.Cookie("rgw_session")
	if err != nil {
		return "", "", false
	}
	return openSession(s.cfg.SessionSecret, cookie.Value, time.Now().Unix())
}

func (s *server) beginSession(w http.ResponseWriter, email string) error {
	csrf, err := randomToken()
	if err != nil {
		return err
	}
	exp := time.Now().Add(14 * 24 * time.Hour).Unix()
	s.setCookie(w, "rgw_session", sealSession(s.cfg.SessionSecret, email, csrf, exp), 14*24*time.Hour)
	return nil
}

func sameToken(got, want string) bool {
	return hmac.Equal([]byte(got), []byte(want))
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.readSession(r); ok {
		http.Redirect(w, r, "/admin", http.StatusFound)
		return
	}
	if r.URL.Query().Get("go") != "1" {
		s.showLogin(w, r)
		return
	}
	if s.cfg.GoogleID == "" || s.cfg.GoogleSecret == "" {
		http.Error(w, "Google sign-in is not configured", http.StatusServiceUnavailable)
		return
	}
	state, err := randomToken()
	if err != nil {
		http.Error(w, "could not start sign-in", http.StatusInternalServerError)
		return
	}
	verifier, err := randomToken()
	if err != nil {
		http.Error(w, "could not start sign-in", http.StatusInternalServerError)
		return
	}
	s.setCookie(w, "rgw_state", state, 10*time.Minute)
	s.setCookie(w, "rgw_verifier", verifier, 10*time.Minute)
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{}
	q.Set("client_id", s.cfg.GoogleID)
	q.Set("redirect_uri", s.cfg.Origin+"/admin/callback")
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("code_challenge", base64.RawURLEncoding.EncodeToString(sum[:]))
	q.Set("code_challenge_method", "S256")
	q.Set("prompt", "select_account")
	q.Set("login_hint", adminEmail)
	http.Redirect(w, r, "https://accounts.google.com/o/oauth2/v2/auth?"+q.Encode(), http.StatusFound)
}

func (s *server) showLogin(w http.ResponseWriter, r *http.Request) {
	v, ok := s.public(w, r)
	if !ok {
		return
	}
	v.Title = "Admin"
	if r.URL.Query().Get("error") == "1" {
		v.Error = "That Google account cannot open the admin."
	}
	s.render(w, "page-login", v)
}

func (s *server) callback(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("error") != "" {
		http.Redirect(w, r, "/admin/login?error=1", http.StatusFound)
		return
	}
	state, err1 := r.Cookie("rgw_state")
	verifier, err2 := r.Cookie("rgw_verifier")
	if err1 != nil || err2 != nil || !sameToken(r.URL.Query().Get("state"), state.Value) {
		http.Error(w, "sign-in expired", http.StatusBadRequest)
		return
	}
	email, err := s.googleEmail(r.Context(), r.URL.Query().Get("code"), verifier.Value)
	if err != nil || !strings.EqualFold(email, adminEmail) {
		http.Redirect(w, r, "/admin/login?error=1", http.StatusFound)
		return
	}
	s.clearCookie(w, "rgw_state")
	s.clearCookie(w, "rgw_verifier")
	if err := s.beginSession(w, adminEmail); err != nil {
		http.Error(w, "could not start the session", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "could not read the form", http.StatusBadRequest)
		return
	}
	_, csrf, ok := s.readSession(r)
	if !ok || !sameToken(r.FormValue("csrf"), csrf) {
		http.Error(w, "the form expired", http.StatusBadRequest)
		return
	}
	s.clearCookie(w, "rgw_session")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *server) googleEmail(ctx context.Context, code, verifier string) (string, error) {
	token, err := s.googleToken(ctx, code, verifier)
	if err != nil {
		return "", err
	}
	return s.googleUser(ctx, token)
}

func (s *server) googleToken(ctx context.Context, code, verifier string) (string, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("client_id", s.cfg.GoogleID)
	form.Set("client_secret", s.cfg.GoogleSecret)
	form.Set("redirect_uri", s.cfg.Origin+"/admin/callback")
	form.Set("code_verifier", verifier)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || resp.StatusCode != http.StatusOK {
		return "", errors.New("google rejected the code")
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if json.Unmarshal(body, &tok) != nil || tok.AccessToken == "" {
		return "", errors.New("google returned no access token")
	}
	return tok.AccessToken, nil
}

func (s *server) googleUser(ctx context.Context, token string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || resp.StatusCode != http.StatusOK {
		return "", errors.New("google did not share the account")
	}
	var info struct {
		Email    string `json:"email"`
		Verified bool   `json:"verified_email"`
	}
	if json.Unmarshal(body, &info) != nil || !info.Verified {
		return "", errors.New("google did not share a verified email")
	}
	return info.Email, nil
}
