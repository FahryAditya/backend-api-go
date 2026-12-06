package handler

import (
	"backend-test/internal/response"
	"net/http"
	"runtime"
	"time"

	"gorm.io/gorm"
)

// HealthHandler reports database connectivity and runtime memory metrics.
type HealthHandler struct {
	db        *gorm.DB
	startedAt time.Time
}

func NewHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{db: db, startedAt: time.Now()}
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	sqlDB, err := h.db.DB()
	dbStatus := "connected"
	if err != nil || sqlDB.PingContext(r.Context()) != nil {
		dbStatus = "disconnected"
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	response.OK(w, http.StatusOK, "CBT Go API healthy", map[string]any{
		"status":     "ok",
		"database":   dbStatus,
		"uptimeSec":  int(time.Since(h.startedAt).Seconds()),
		"goroutines": runtime.NumGoroutine(),
		"ramAllocMB": float64(mem.Alloc) / 1024.0 / 1024.0,
	})
}
