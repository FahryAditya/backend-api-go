package handler

import (
	"backend-test/internal/cache"
	"backend-test/internal/config"
	"backend-test/internal/database"
	"backend-test/internal/router"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
)

var (
	once       sync.Once
	appHandler http.Handler
	initErr    error
)

func initApp() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Printf("database init failed: %v", err)
		initErr = err
		return
	}

	if cfg.SeedOnStart {
		if err := database.SeedIfEmpty(db); err != nil {
			log.Printf("database seed failed: %v", err)
			initErr = err
			return
		}
	}

	memCache := cache.NewMemoryCache()
	appHandler = router.New(db, cfg, memCache)
}

// Handler is the Vercel Serverless Function entrypoint for all API routes.
func Handler(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("panic recovered in Vercel handler: %v", rec)
			http.Error(w, fmt.Sprintf("internal server error: %v", rec), http.StatusInternalServerError)
		}
	}()

	// Restore original request path when routed via vercel.json rewrite (?__path=...).
	q := r.URL.Query()
	if q.Has("__path") {
		origPath := q.Get("__path")
		for strings.HasPrefix(origPath, "//") {
			origPath = origPath[1:]
		}
		if !strings.HasPrefix(origPath, "/") {
			origPath = "/" + origPath
		}
		r.URL.Path = origPath
		r.URL.RawPath = ""
		q.Del("__path")
		r.URL.RawQuery = q.Encode()
	} else if r.URL.Path == "/api/index.go" || r.URL.Path == "/api/index" {
		r.URL.Path = "/"
		r.URL.RawPath = ""
	}

	once.Do(initApp)
	if initErr != nil {
		http.Error(w, "service initialization failed: "+initErr.Error(), http.StatusInternalServerError)
		return
	}
	appHandler.ServeHTTP(w, r)
}
