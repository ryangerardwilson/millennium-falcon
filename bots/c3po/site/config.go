package main

import (
	"errors"
	"os"
	"strings"
)

type config struct {
	Host        string
	Port        string
	DatabaseURL string
	Origin      string
	MediaDir    string
	AppEnv      string
	Secure      bool
}

func loadConfig() (config, error) {
	candidates := []string{"config.env", "../config.env", "../../config.env", "config.env.example"}
	if path := strings.TrimSpace(os.Getenv("SITE_CONFIG")); path != "" {
		candidates = []string{path}
	}
	vals := map[string]string{}
	for _, p := range candidates {
		if raw, err := os.ReadFile(p); err == nil {
			vals = parseEnv(string(raw))
			break
		}
	}

	cfg := config{
		Host:        first(os.Getenv("HOST"), vals["HOST"], "127.0.0.1"),
		Port:        first(os.Getenv("PORT"), vals["PORT"], "8080"),
		DatabaseURL: first(os.Getenv("DATABASE_URL"), vals["DATABASE_URL"]),
		Origin:      strings.TrimRight(first(os.Getenv("PUBLIC_ORIGIN"), vals["PUBLIC_ORIGIN"], "http://127.0.0.1:8080"), "/"),
		MediaDir:    first(os.Getenv("MEDIA_DIR"), vals["MEDIA_DIR"], "data/media"),
		AppEnv:      first(os.Getenv("APP_ENV"), vals["APP_ENV"], "local"),
	}
	if cfg.DatabaseURL == "" {
		return config{}, errors.New("DATABASE_URL is required")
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
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
