package router

import (
	"backend-test/app/cache"
	"backend-test/app/config"
	"backend-test/app/handler"
	mw "backend-test/app/middleware"
	"backend-test/app/response"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"
)

// New builds the Chi router with CORS, rate limiting, auth/role guards, and all CBT routes.
func New(db *gorm.DB, cfg config.Config, memCache *cache.MemoryCache) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	if os.Getenv("VERCEL") == "" && os.Getenv("LOG_REQUESTS") != "false" {
		r.Use(middleware.Logger)
	}
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(corsMiddleware)

	healthH := handler.NewHealthHandler(db)
	authH := handler.NewAuthHandler(db, cfg.JWTSecret)
	bankH := handler.NewBankSoalHandler(db, memCache)
	ujianH := handler.NewUjianHandler(db, memCache)
	examH := handler.NewExamHandler(db, memCache)
	proctorH := handler.NewProctoringHandler(db, memCache)
	nilaiH := handler.NewNilaiHandler(db)
	siswaH := handler.NewSiswaHandler(db)

	authGuard := mw.Auth(cfg.JWTSecret)
	adminOrGuru := mw.RequireRole("ADMIN", "GURU")
	onlyAdmin := mw.RequireRole("ADMIN")
	onlySiswa := mw.RequireRole("SISWA")

	authLimiter := mw.RateLimit(300, time.Minute)
	answerLimiter := mw.RateLimitByUserOrIP(60, time.Minute)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		response.OK(w, http.StatusOK, "CBT Sekolah Go API is running", map[string]string{
			"health": "/api/health",
		})
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusNotFound, map[string]any{
			"success": false,
			"message": "Endpoint tidak ditemukan",
			"path":    r.URL.Path,
		})
	})

	r.Route("/api", func(api chi.Router) {
		api.Use(mw.RateLimit(3000, time.Minute))

		api.Get("/health", healthH.Check)

		api.Route("/auth", func(r chi.Router) {
			r.With(authLimiter).Post("/login", authH.Login)
			r.With(authLimiter).Post("/student-enter", authH.StudentEnter)
			r.With(authGuard).Get("/me", authH.Me)
		})

		api.Route("/bank-soal", func(r chi.Router) {
			r.Use(authGuard, adminOrGuru)
			r.Get("/", bankH.List)
			r.Post("/parse-word", bankH.ParseWord)
			r.Get("/{id}/soal", bankH.GetSoal)
			r.Post("/", bankH.Create)
			r.Put("/{id}", bankH.Update)
			r.Delete("/{id}", bankH.Delete)
			r.Post("/{id}/soal", bankH.AddSoal)
			r.Post("/{id}/soal/import", bankH.ImportSoalBulk)
			r.Put("/soal/{soalId}", bankH.UpdateSoal)
			r.Delete("/soal/{soalId}", bankH.DeleteSoal)
		})

		api.Route("/ujian", func(r chi.Router) {
			r.Get("/classes/all", ujianH.GetClasses)
			r.With(authGuard).Get("/", ujianH.List)
			r.Group(func(priv chi.Router) {
				priv.Use(authGuard, adminOrGuru)
				priv.Post("/", ujianH.Create)
				priv.Get("/cleanup/summary", ujianH.GetCleanupSummary)
				priv.With(onlyAdmin).Post("/cleanup", ujianH.CleanupData)
				priv.Patch("/{id}/start", ujianH.StartExamBank)
				priv.Patch("/{id}/finish", ujianH.FinishExamBank)
				priv.Patch("/{id}/token", ujianH.RegenerateToken)
				priv.Patch("/{id}/kkm", ujianH.UpdateKKM)
				priv.Delete("/{id}", ujianH.Delete)
				priv.Post("/classes", ujianH.AddClass)
			})
		})

		api.Route("/exam", func(r chi.Router) {
			r.Use(authGuard, onlySiswa)
			r.Post("/start", examH.Start)
			r.Get("/status", examH.CheckStatus)
			r.Get("/status/{sesiId}", examH.CheckStatus)
			r.With(answerLimiter).Put("/answer", examH.SaveAnswer)
			r.With(answerLimiter).Put("/answers/batch", examH.SaveAnswersBatch)
			r.Post("/violation", examH.RecordViolation)
			r.Post("/submit", examH.Submit)
		})

		api.Route("/proctoring", func(r chi.Router) {
			r.With(authGuard).Get("/broadcast/active", proctorH.GetActiveBroadcast)
			r.Group(func(priv chi.Router) {
				priv.Use(authGuard, adminOrGuru)
				priv.Get("/", proctorH.GetLive)
				priv.Get("/{ujianId}", proctorH.GetLive)
				priv.Post("/unlock", proctorH.UnlockSession)
				priv.Post("/reset-login", proctorH.ResetLogin)
				priv.Post("/reset-answers", proctorH.ResetAnswers)
				priv.Post("/add-time", proctorH.AddTime)
				priv.Post("/warn", proctorH.Warn)
				priv.Post("/broadcast", proctorH.Broadcast)
			})
		})

		api.Route("/nilai", func(r chi.Router) {
			r.Use(authGuard, adminOrGuru)
			r.Get("/detail/{sesiId}", nilaiH.Detail)
			r.Get("/{ujianId}/export-excel", nilaiH.ExportExcel)
			r.Get("/{ujianId}/analisis-soal/{soalId}", nilaiH.AnalisisSoal)
			r.Get("/", nilaiH.List)
			r.Get("/{ujianId}", nilaiH.List)
		})

		api.Route("/siswa", func(r chi.Router) {
			r.Use(authGuard, adminOrGuru)
			r.Get("/", siswaH.List)
			r.Post("/import", siswaH.ImportBulk)
			r.Post("/parse-excel", siswaH.ParseExcel)
			r.Delete("/{id}", siswaH.Delete)
		})
	})

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Accept")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
