package handler

import (
	"backend-test/internal/cache"
	"backend-test/internal/config"
	"backend-test/internal/database"
	"backend-test/internal/router"
	"net/http"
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
		initErr = err
		return
	}

	if cfg.SeedOnStart {
		if err := database.SeedIfEmpty(db); err != nil {
			initErr = err
			return
		}
	}

	memCache := cache.NewMemoryCache()
	appHandler = router.New(db, cfg, memCache)
}

// Handler is the Vercel Serverless Function entrypoint for all API routes.
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(initApp)
	if initErr != nil {
		http.Error(w, "service initialization failed: "+initErr.Error(), http.StatusInternalServerError)
		return
	}
	appHandler.ServeHTTP(w, r)
}
