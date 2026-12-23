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
		fmt.Fprintln(os.Stderr, "templates")
		os.Exit(1)
	}
	app.tpl = tpl
	ctx := context.Background()
	if err := app.migrate(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "schema")
		os.Exit(1)
	}
	if err := app.seed(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "seed")
		os.Exit(1)
	}
	if _, err := app.loadCadence(ctx, db); err != nil {
		fmt.Fprintln(os.Stderr, "schedule")
		os.Exit(1)
	}
	go app.mailLoop(ctx, time.Minute)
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

// openDB opens the site database through GORM with at most five connections. It does not connect yet;
// the first statement, in migrate, does.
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
	mux.HandleFunc("GET /search", s.searchPage)
	mux.HandleFunc("POST /subscribe", s.subscribe)
	mux.HandleFunc("GET /unsubscribe", s.unsubscribePage)
	mux.HandleFunc("POST /unsubscribe", s.unsubscribe)
	mux.HandleFunc("GET /about", s.simplePage)
	mux.HandleFunc("GET /privacy", s.simplePage)
	mux.HandleFunc("GET /fulfillment", s.simplePage)
	mux.HandleFunc("GET /essays", s.essayIndex)
	mux.HandleFunc("GET /essays/{slug}", s.essay)
	mux.HandleFunc("GET /resources", s.resources)
	mux.HandleFunc("GET /guides/{slug}", s.guide)
	mux.HandleFunc("GET /admin/login", s.login)
	mux.HandleFunc("GET /admin/callback", s.callback)
	mux.HandleFunc("POST /admin/logout", s.logout)
	mux.HandleFunc("GET /admin", s.adminHome)
	mux.HandleFunc("GET /admin/landing", s.editLanding)
	mux.HandleFunc("POST /admin/landing", s.saveLanding)
	mux.HandleFunc("GET /admin/posts", s.editPosts)
	mux.HandleFunc("GET /admin/posts/new", s.newPost)
	mux.HandleFunc("POST /admin/posts", s.createPost)
	mux.HandleFunc("POST /admin/posts/schedule", s.saveSchedule)
	mux.HandleFunc("GET /admin/posts/{slug}", s.editPost)
	mux.HandleFunc("POST /admin/posts/{slug}", s.savePostForm)
	mux.HandleFunc("POST /admin/posts/{slug}/up", s.movePostUp)
	mux.HandleFunc("POST /admin/posts/{slug}/down", s.movePostDown)
	mux.HandleFunc("POST /admin/posts/{slug}/delete", s.deletePostForm)
	mux.HandleFunc("GET /admin/pages", s.editPages)
	mux.HandleFunc("POST /admin/pages", s.createPage)
	mux.HandleFunc("GET /admin/pages/{slug}", s.editPage)
	mux.HandleFunc("POST /admin/pages/{slug}", s.savePageForm)
	mux.HandleFunc("POST /admin/pages/{slug}/delete", s.deletePageForm)
	mux.HandleFunc("GET /admin/keys", s.editKeys)
	mux.HandleFunc("POST /admin/keys", s.createKeyForm)
	mux.HandleFunc("POST /admin/keys/{id}/delete", s.deleteKeyForm)
	mux.HandleFunc("GET /api/v1/landing", s.apiGetLanding)
	mux.HandleFunc("PUT /api/v1/landing", s.apiPutLanding)
	mux.HandleFunc("GET /api/v1/posts", s.apiListPosts)
	mux.HandleFunc("POST /api/v1/posts", s.apiCreatePost)
	mux.HandleFunc("GET /api/v1/posts/{slug}", s.apiGetPost)
	mux.HandleFunc("PUT /api/v1/posts/{slug}", s.apiPutPost)
	mux.HandleFunc("DELETE /api/v1/posts/{slug}", s.apiDeletePost)
	mux.HandleFunc("GET /api/v1/pages", s.apiListPages)
	mux.HandleFunc("GET /api/v1/pages/{slug}", s.apiGetPage)
	mux.HandleFunc("PUT /api/v1/pages/{slug}", s.apiPutPage)
	mux.HandleFunc("DELETE /api/v1/pages/{slug}", s.apiDeletePage)
	mux.HandleFunc("GET /api/v1/schedule", s.apiGetSchedule)
	mux.HandleFunc("PUT /api/v1/schedule", s.apiPutSchedule)
	mux.HandleFunc("POST /api/v1/posts/{slug}/up", s.apiPostUp)
	mux.HandleFunc("POST /api/v1/posts/{slug}/down", s.apiPostDown)
	mux.HandleFunc("PUT /api/v1/media/{name}", s.apiPutMedia)
	mux.HandleFunc("GET /api/v1/keys", s.apiListKeys)
	mux.HandleFunc("POST /api/v1/keys", s.apiCreateKey)
	mux.HandleFunc("DELETE /api/v1/keys/{id}", s.apiDeleteKey)
	mux.HandleFunc("GET /{$}", s.homePage)
	return mux
}
