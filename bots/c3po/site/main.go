package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ryangerardwilson.com/site/internal/domain"
	"ryangerardwilson.com/site/internal/httpapi"
	"ryangerardwilson.com/site/internal/repo"
	"ryangerardwilson.com/site/internal/seed"
)

type diskMedia struct {
	dir string
}

func (m diskMedia) WritePhoto(slot domain.MediaSlot, raw []byte) (string, error) {
	jpg, err := preparePhoto(raw)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return "", err
	}
	name := string(slot) + ".jpg"
	dst := filepath.Join(m.dir, name)
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, jpg, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return "/media/" + name, nil
}

func (m diskMedia) DeletePhoto(urlPath string) error {
	name := strings.TrimPrefix(urlPath, "/media/")
	if name == "" || name == urlPath || strings.Contains(name, "/") {
		return nil
	}
	err := os.Remove(filepath.Join(m.dir, name))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	store, err := repo.Open(cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "database")
		return 1
	}
	ctx := context.Background()
	if err := store.Migrate(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "schema:", err)
		return 1
	}
	svc := &domain.Service{
		Store: store,
		Media: diskMedia{dir: cfg.MediaDir},
	}

	switch cmd {
	case "migrate":
		fmt.Fprintln(os.Stderr, "migrations applied")
		return 0
	case "seed":
		if err := seed.CheckLocalEnvironment(cfg.DatabaseURL, cfg.Origin, cfg.AppEnv); err != nil {
			fmt.Fprintln(os.Stderr, "seed refused:", err)
			return 1
		}
		if err := seed.Seed(ctx, svc, time.Now().UTC()); err != nil {
			fmt.Fprintln(os.Stderr, "seed:", err)
			return 1
		}
		fmt.Fprintln(os.Stderr, "local synthetic seed complete (Bearer "+seed.LocalDevAPIKey+")")
		return 0
	case "reset":
		if err := seed.CheckLocalEnvironment(cfg.DatabaseURL, cfg.Origin, cfg.AppEnv); err != nil {
			fmt.Fprintln(os.Stderr, "reset refused:", err)
			return 1
		}
		if err := seed.Reset(ctx, svc, time.Now().UTC()); err != nil {
			fmt.Fprintln(os.Stderr, "reset:", err)
			return 1
		}
		fmt.Fprintln(os.Stderr, "local synthetic reset complete (Bearer "+seed.LocalDevAPIKey+")")
		return 0
	case "serve":
		app, err := httpapi.New(svc, httpapi.Config{Origin: cfg.Origin, MediaDir: cfg.MediaDir}, httpapi.Assets{
			SiteCSS:       siteCSS,
			SiteJS:        siteJS,
			TemplatesHTML: templatesHTML,
			AssetPath:     assetPath,
			Markdown:      markdown,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "templates:", err)
			return 1
		}
		srv := &http.Server{
			Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
			Handler:           app.Routes(),
			ReadHeaderTimeout: 5 * time.Second,
		}
		fmt.Fprintln(os.Stderr, "listening on "+srv.Addr)
		if err := srv.ListenAndServe(); err != nil {
			fmt.Fprintln(os.Stderr, "stopped")
			return 1
		}
		return 0
	default:
		fmt.Fprintln(os.Stderr, "usage: site [serve|migrate|seed|reset]")
		return 2
	}
}
