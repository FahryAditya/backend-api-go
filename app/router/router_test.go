package router_test

import (
	"backend-test/app/cache"
	"backend-test/app/config"
	"backend-test/app/database"
	"backend-test/app/router"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func setupTestApp(t *testing.T) http.Handler {
	t.Helper()
	cfg := config.Config{
		Port:        "8080",
		DBPath:      "file:" + t.Name() + "?mode=memory&cache=shared",
		JWTSecret:   "test-secret",
		SeedOnStart: true,
		AutoMigrate: true,
	}
	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	if err := database.SeedIfEmpty(db); err != nil {
		t.Fatalf("seed db: %v", err)
	}
	return router.New(db, cfg, cache.NewMemoryCache())
}

func doJSON(t *testing.T, h http.Handler, method, path, token string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			t.Fatalf("encode payload: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &body)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestEndToEndCBTFlow(t *testing.T) {
	app := setupTestApp(t)

	// 1. Health check
	rec := doJSON(t, app, http.MethodGet, "/api/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("health expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Security checks: public & student cannot access bank-soal, nilai, proctoring
	if r := doJSON(t, app, http.MethodGet, "/api/bank-soal", "", nil); r.Code != http.StatusUnauthorized {
		t.Fatalf("public /api/bank-soal expected 401, got %d", r.Code)
	}
	if r := doJSON(t, app, http.MethodGet, "/api/ujian", "", nil); r.Code != http.StatusUnauthorized {
		t.Fatalf("public /api/ujian expected 401, got %d", r.Code)
	}

	// Admin login to get exam token & verify privileged routes
	rec = doJSON(t, app, http.MethodPost, "/api/auth/login", "", map[string]string{
		"username": "admin",
		"password": "admin123",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("admin login expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var adminLogin struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &adminLogin)
	adminToken := adminLogin.Data.Token

	// Siswa login
	rec = doJSON(t, app, http.MethodPost, "/api/auth/login", "", map[string]string{
		"username": "siswa1",
		"password": "siswa123",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("login expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var loginResp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &loginResp)
	siswaToken := loginResp.Data.Token
	if siswaToken == "" {
		t.Fatalf("expected non-empty JWT token")
	}

	// Siswa must get 403 on bank-soal, nilai, proctoring
	if r := doJSON(t, app, http.MethodGet, "/api/bank-soal", siswaToken, nil); r.Code != http.StatusForbidden {
		t.Fatalf("siswa /api/bank-soal expected 403, got %d", r.Code)
	}
	if r := doJSON(t, app, http.MethodGet, "/api/nilai", siswaToken, nil); r.Code != http.StatusForbidden {
		t.Fatalf("siswa /api/nilai expected 403, got %d", r.Code)
	}
	if r := doJSON(t, app, http.MethodGet, "/api/proctoring", siswaToken, nil); r.Code != http.StatusForbidden {
		t.Fatalf("siswa /api/proctoring expected 403, got %d", r.Code)
	}

	// Siswa listing /api/ujian must NOT see exam token
	rec = doJSON(t, app, http.MethodGet, "/api/ujian", siswaToken, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("siswa list ujian expected 200, got %d", rec.Code)
	}
	var siswaUjianResp struct {
		Data []struct {
			ID    string `json:"id"`
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &siswaUjianResp)
	if len(siswaUjianResp.Data) == 0 || siswaUjianResp.Data[0].Token != "" {
		t.Fatalf("expected exam token hidden from siswa, got %+v", siswaUjianResp.Data)
	}

	// 3. Admin lists active exams (with token)
	rec = doJSON(t, app, http.MethodGet, "/api/ujian", adminToken, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list ujian expected 200, got %d", rec.Code)
	}
	var ujianResp struct {
		Data []struct {
			ID    string `json:"id"`
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ujianResp)
	if len(ujianResp.Data) == 0 || ujianResp.Data[0].Token == "" {
		t.Fatalf("expected seeded ujian with token for admin")
	}
	ujianID := ujianResp.Data[0].ID
	examToken := ujianResp.Data[0].Token

	// 4. Siswa starts exam
	rec = doJSON(t, app, http.MethodPost, "/api/exam/start", siswaToken, map[string]string{
		"ujianId": ujianID,
		"token":   examToken,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("exam start expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "isKunci") {
		t.Fatalf("answer key leaked in exam start response!")
	}

	var startResp struct {
		Data struct {
			Sesi struct {
				ID string `json:"id"`
			} `json:"sesi"`
			Soal []struct {
				ID             string `json:"id"`
				PilihanJawaban []struct {
					ID   string `json:"id"`
					Teks string `json:"teks"`
				} `json:"pilihanJawaban"`
			} `json:"soal"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &startResp)
	sesiID := startResp.Data.Sesi.ID
	soalID := startResp.Data.Soal[0].ID

	var pancasilaOptID string
	for _, opt := range startResp.Data.Soal[0].PilihanJawaban {
		if opt.Teks == "Pancasila" {
			pancasilaOptID = opt.ID
			break
		}
	}
	if pancasilaOptID == "" {
		t.Fatalf("expected option 'Pancasila'")
	}

	// 5. Batch save answer
	rec = doJSON(t, app, http.MethodPut, "/api/exam/answers/batch", siswaToken, map[string]any{
		"sesiUjianId": sesiID,
		"answers": []map[string]any{
			{"soalId": soalID, "pilihanId": pancasilaOptID, "isRaguRagu": false},
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("save batch expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 6. Submit exam and verify deterministic score = 100
	rec = doJSON(t, app, http.MethodPost, "/api/exam/submit", siswaToken, map[string]string{
		"sesiUjianId": sesiID,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("submit expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var submitResp struct {
		Data struct {
			Result struct {
				Score    float64 `json:"score"`
				IsPassed bool    `json:"isPassed"`
			} `json:"result"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &submitResp)
	if submitResp.Data.Result.Score != 100 || !submitResp.Data.Result.IsPassed {
		t.Fatalf("expected score 100 and isPassed=true, got %+v", submitResp.Data.Result)
	}

	// 7. Verify admin can read score in /api/nilai/{ujianId} and export Excel
	rec = doJSON(t, app, http.MethodGet, "/api/nilai/"+ujianID, adminToken, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("nilai expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app, http.MethodGet, "/api/nilai/"+ujianID+"/export-excel", adminToken, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "spreadsheetml") {
		t.Fatalf("export-excel expected 200 xlsx, got %d (%s)", rec.Code, rec.Header().Get("Content-Type"))
	}

	// 8. Verify parse-word & cleanup summary
	rec = doJSON(t, app, http.MethodPost, "/api/bank-soal/parse-word", adminToken, map[string]any{
		"rawText": "1. Dasar negara Indonesia adalah?\nA. Pancasila\nB. UUD 1945\nKunci: A",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("parse-word expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(t, app, http.MethodGet, "/api/ujian/cleanup/summary", adminToken, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("cleanup summary expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestConcurrentLoginAndExamStart(t *testing.T) {
	app := setupTestApp(t)

	// Get exam ID & token as admin
	rec := doJSON(t, app, http.MethodPost, "/api/auth/login", "", map[string]string{
		"username": "admin",
		"password": "admin123",
	})
	var adminLogin struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &adminLogin)

	rec = doJSON(t, app, http.MethodGet, "/api/ujian", adminLogin.Data.Token, nil)
	var ujianResp struct {
		Data []struct {
			ID    string `json:"id"`
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ujianResp)
	ujianID := ujianResp.Data[0].ID
	examToken := ujianResp.Data[0].Token

	// Run 12 concurrent student logins + exam starts from the same IP
	var wg sync.WaitGroup
	errs := make(chan string, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lr := doJSON(t, app, http.MethodPost, "/api/auth/login", "", map[string]string{
				"username": "siswa1",
				"password": "siswa123",
			})
			if lr.Code != http.StatusOK {
				errs <- "login status " + http.StatusText(lr.Code)
				return
			}
			var sLogin struct {
				Data struct {
					Token string `json:"token"`
				} `json:"data"`
			}
			_ = json.Unmarshal(lr.Body.Bytes(), &sLogin)

			sr := doJSON(t, app, http.MethodPost, "/api/exam/start", sLogin.Data.Token, map[string]string{
				"ujianId": ujianID,
				"token":   examToken,
			})
			if sr.Code != http.StatusOK {
				errs <- "exam start status " + http.StatusText(sr.Code)
			}
		}()
	}
	wg.Wait()
	close(errs)

	for e := range errs {
		t.Fatalf("concurrent error: %s", e)
	}
}

func BenchmarkRootEndpoint(b *testing.B) {
	cfg := config.Config{
		Port:        "8080",
		DBPath:      "file:" + b.Name() + "?mode=memory&cache=shared",
		JWTSecret:   "bench-secret",
		SeedOnStart: false,
		AutoMigrate: true,
	}
	db, err := database.Connect(cfg)
	if err != nil {
		b.Fatalf("connect db: %v", err)
	}
	app := router.New(db, cfg, cache.NewMemoryCache())

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("unexpected status %d", rec.Code)
			}
		}
	})
}
