package main

import (
	"errors"
	"os"
	"strings"
)

type config struct {
	Host          string
	Port          string
	DatabaseURL   string
	GoogleID      string
	GoogleSecret  string
	SessionSecret string
	Origin        string
	MediaDir      string
	GmailID       string
	GmailSecret   string
	GmailRefresh  string
	Secure        bool
}

func loadConfig() (config, error) {
	path := os.Getenv("SITE_CONFIG")
	if path == "" {
		path = "config.env"
	}
	vals := map[string]string{}
	if raw, err := os.ReadFile(path); err == nil {
		vals = parseEnv(string(raw))
	}
	cfg := config{
		Host:          first(os.Getenv("HOST"), vals["HOST"], "127.0.0.1"),
		Port:          first(os.Getenv("PORT"), vals["PORT"], "8080"),
		DatabaseURL:   first(os.Getenv("DATABASE_URL"), vals["DATABASE_URL"]),
		GoogleID:      first(os.Getenv("GOOGLE_CLIENT_ID"), vals["GOOGLE_CLIENT_ID"]),
		GoogleSecret:  first(os.Getenv("GOOGLE_CLIENT_SECRET"), vals["GOOGLE_CLIENT_SECRET"]),
		SessionSecret: first(os.Getenv("SESSION_SECRET"), vals["SESSION_SECRET"]),
		Origin:        strings.TrimRight(first(os.Getenv("PUBLIC_ORIGIN"), vals["PUBLIC_ORIGIN"], "http://127.0.0.1:8080"), "/"),
		MediaDir:      first(os.Getenv("MEDIA_DIR"), vals["MEDIA_DIR"], "data/media"),
		GmailID:       first(os.Getenv("GMAIL_CLIENT_ID"), vals["GMAIL_CLIENT_ID"]),
		GmailSecret:   first(os.Getenv("GMAIL_CLIENT_SECRET"), vals["GMAIL_CLIENT_SECRET"]),
		GmailRefresh:  first(os.Getenv("GMAIL_REFRESH_TOKEN"), vals["GMAIL_REFRESH_TOKEN"]),
	}
	if cfg.DatabaseURL == "" || cfg.SessionSecret == "" {
		return config{}, errors.New("DATABASE_URL and SESSION_SECRET are required")
	}
	cfg.Secure = strings.HasPrefix(cfg.Origin, "https://")
	return cfg, nil
}

func parseEnv(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return out
}

func first(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
