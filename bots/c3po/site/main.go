package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	db, err := openDB(cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "database")
		os.Exit(1)
	}
	app := &server{db: db, cfg: cfg}
	tpl, err := parseTemplatesMedia(app.mediaSrc)
	if err != nil {
		fmt.Fprintln(os.Stderr, "templates:", err)
		os.Exit(1)
	}
	app.tpl = tpl
	ctx := context.Background()
	if err := app.migrate(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "schema:", err)
		os.Exit(1)
	}
	if err := app.seed(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
	srv := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Fprintln(os.Stderr, "listening on "+srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "stopped")
		os.Exit(1)
	}
}

func openDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard, SkipDefaultTransaction: true, DisableAutomaticPing: true})
	if err != nil {
		return nil, err
	}
	conns, err := db.DB()
	if err != nil {
		return nil, err
	}
	conns.SetMaxOpenConns(5)
	conns.SetMaxIdleConns(5)
	return db, nil
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /favicon.svg", s.favicon)
	mux.HandleFunc("GET /static/{file}", s.static)
	mux.HandleFunc("GET /media/{name}", s.media)
	mux.HandleFunc("GET /rss.xml", s.rss)
	mux.HandleFunc("GET /search.json", s.searchJSON)
	mux.HandleFunc("GET /about", s.aboutPage)
	mux.HandleFunc("GET /logs", s.logsIndex)
	mux.HandleFunc("GET /logs/{slug}", s.logDetail)
	mux.HandleFunc("GET /releases", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/logs", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /releases/{slug}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/logs/"+r.PathValue("slug"), http.StatusMovedPermanently)
	})

	// Admin JSON API (Bearer rgw_... auth)
	mux.HandleFunc("GET /api/v1/landing", s.apiGetLanding)
	mux.HandleFunc("PUT /api/v1/landing", s.apiPutLanding)
	mux.HandleFunc("PUT /api/v1/media/{name}", s.apiPutMedia)
	mux.HandleFunc("GET /api/v1/releases", s.apiListReleases)
	mux.HandleFunc("POST /api/v1/releases", s.apiCreateRelease)
	mux.HandleFunc("GET /api/v1/releases/{slug}", s.apiGetRelease)
	mux.HandleFunc("PUT /api/v1/releases/{slug}", s.apiPutRelease)
	mux.HandleFunc("DELETE /api/v1/releases/{slug}", s.apiDeleteRelease)
	mux.HandleFunc("GET /api/v1/pages", s.apiListPages)
	mux.HandleFunc("GET /api/v1/pages/{slug}", s.apiGetPage)
	mux.HandleFunc("PUT /api/v1/pages/{slug}", s.apiPutPage)
	mux.HandleFunc("DELETE /api/v1/pages/{slug}", s.apiDeletePage)
	mux.HandleFunc("GET /api/v1/keys", s.apiListKeys)
	mux.HandleFunc("POST /api/v1/keys", s.apiCreateKey)
	mux.HandleFunc("DELETE /api/v1/keys/{id}", s.apiDeleteKey)

	mux.HandleFunc("GET /{$}", s.homePage)
	return mux
}
