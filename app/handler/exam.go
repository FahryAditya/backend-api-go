package handler

import (
	"backend-test/app/cache"
	"backend-test/app/middleware"
	"backend-test/app/model"
	"backend-test/app/pkg"
	"backend-test/app/response"
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ExamHandler handles student exam execution, answer saving, violations, and submission.
type ExamHandler struct {
	db    *gorm.DB
	cache *cache.MemoryCache
}

func NewExamHandler(db *gorm.DB, cache *cache.MemoryCache) *ExamHandler {
	return &ExamHandler{db: db, cache: cache}
}

func (h *ExamHandler) getCachedUjian(ctx context.Context, ujianID string) (*model.Ujian, error) {
	key := "ujian:" + ujianID
	if h.cache != nil {
		if val, ok := h.cache.Get(key); ok {
			if u, ok := val.(model.Ujian); ok {
				return &u, nil
			}
		}
	}

	var ujian model.Ujian
	if err := h.db.WithContext(ctx).Preload("TargetKelas").First(&ujian, "id = ?", ujianID).Error; err != nil {
		return nil, err
	}
	if h.cache != nil {
		h.cache.Set(key, ujian, 2*time.Minute)
	}
	return &ujian, nil
}

func (h *ExamHandler) getCachedSoal(ctx context.Context, bankSoalID string) ([]model.Soal, error) {
	key := "banksoal:soal:" + bankSoalID
	if h.cache != nil {
		if val, ok := h.cache.Get(key); ok {
			if list, ok := val.([]model.Soal); ok {
				cp := make([]model.Soal, len(list))
				copy(cp, list)
				return cp, nil
			}
		}
	}

	var soalList []model.Soal
	err := h.db.WithContext(ctx).
		Preload("PilihanJawaban", func(db *gorm.DB) *gorm.DB {
			return db.Order("label asc")
		}).
		Where("bank_soal_id = ?", bankSoalID).
		Order("nomor_urut asc").
		Find(&soalList).Error
	if err != nil {
		return nil, err
	}
	if h.cache != nil {
		h.cache.Set(key, soalList, 10*time.Minute)
	}
	cp := make([]model.Soal, len(soalList))
	copy(cp, soalList)
	return cp, nil
}

type examOptionDTO struct {
	ID        string  `json:"id"`
	Label     string  `json:"label"`
	Teks      string  `json:"teks"`
	GambarURL *string `json:"gambarUrl,omitempty"`
}

type examSoalDTO struct {
	ID             string          `json:"id"`
	NomorUrut      int             `json:"nomorUrut"`
	TipeSoal       model.TipeSoal  `json:"tipeSoal"`
	Pertanyaan     string          `json:"pertanyaan"`
	GambarURL      *string         `json:"gambarUrl,omitempty"`
	AudioURL       *string         `json:"audioUrl,omitempty"`
	BobotNilai     float64         `json:"bobotNilai"`
	PilihanJawaban []examOptionDTO `json:"pilihanJawaban"`
}

func (h *ExamHandler) Start(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUser(r.Context())
	var req struct {
		UjianID string `json:"ujianId"`
		Token   string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UjianID == "" {
		response.Error(w, http.StatusBadRequest, "ujianId wajib diisi")
		return
	}

	ujian, err := h.getCachedUjian(r.Context(), req.UjianID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan")
		return
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat ujian")
		return
	}

	if ujian.Status != model.StatusUjianAktif {
		response.Error(w, http.StatusForbidden, "Ujian belum aktif atau sudah selesai")
		return
	}
	if ujian.Token != nil && *ujian.Token != "" && !strings.EqualFold(strings.TrimSpace(req.Token), *ujian.Token) {
		response.Error(w, http.StatusUnauthorized, "Token ujian salah")
		return
	}

	var sesi model.SesiUjian
	err = h.db.WithContext(r.Context()).
		Where("ujian_id = ? AND siswa_id = ?", ujian.ID, claims.UserID).
		First(&sesi).Error

	now := time.Now()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		sisaDetik := ujian.DurasiMenit * 60
		ip := r.RemoteAddr
		ua := r.UserAgent()
		sesi = model.SesiUjian{
			UjianID:        ujian.ID,
			SiswaID:        claims.UserID,
			Status:         model.StatusSesiSedangMengerjakan,
			WaktuMulai:     &now,
			SisaWaktuDetik: &sisaDetik,
			IPAddress:      &ip,
			UserAgent:      &ua,
		}
		if err := h.db.WithContext(r.Context()).Create(&sesi).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Gagal memulai sesi ujian")
			return
		}
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat sesi ujian")
		return
	} else {
		if sesi.Status == model.StatusSesiTerkunci {
			response.Error(w, http.StatusForbidden, "Sesi ujian terkunci karena pelanggaran. Hubungi pengawas.")
			return
		}
		if sesi.Status == model.StatusSesiSelesai {
			response.Error(w, http.StatusForbidden, "Anda sudah menyelesaikan ujian ini")
			return
		}
		if sesi.Status == model.StatusSesiBelumMulai {
			sisaDetik := ujian.DurasiMenit * 60
			sesi.Status = model.StatusSesiSedangMengerjakan
			sesi.WaktuMulai = &now
			sesi.SisaWaktuDetik = &sisaDetik
			_ = h.db.WithContext(r.Context()).Save(&sesi).Error
		}
	}

	soalList, err := h.getCachedSoal(r.Context(), ujian.BankSoalID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat soal ujian")
		return
	}

	if ujian.AcakSoal {
		rand.Shuffle(len(soalList), func(i, j int) { soalList[i], soalList[j] = soalList[j], soalList[i] })
	}

	dtoList := make([]examSoalDTO, 0, len(soalList))
	for _, s := range soalList {
		opts := make([]examOptionDTO, 0, len(s.PilihanJawaban))
		for _, p := range s.PilihanJawaban {
			opts = append(opts, examOptionDTO{
				ID:        p.ID,
				Label:     p.Label,
				Teks:      p.Teks,
				GambarURL: p.GambarURL,
			})
		}
		if ujian.AcakOpsi {
			rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
		}
		dtoList = append(dtoList, examSoalDTO{
			ID:             s.ID,
			NomorUrut:      s.NomorUrut,
			TipeSoal:       s.TipeSoal,
			Pertanyaan:     s.Pertanyaan,
			GambarURL:      s.GambarURL,
			AudioURL:       s.AudioURL,
			BobotNilai:     s.BobotNilai,
			PilihanJawaban: opts,
		})
	}

	var existingAnswers []model.JawabanSiswa
	_ = h.db.WithContext(r.Context()).Where("sesi_ujian_id = ?", sesi.ID).Find(&existingAnswers).Error

	response.OK(w, http.StatusOK, "Sesi ujian siap", map[string]any{
		"sesi":    sesi,
		"ujian":   ujian,
		"soal":    dtoList,
		"answers": existingAnswers,
	})
}

func (h *ExamHandler) CheckStatus(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUser(r.Context())
	sesiID := chi.URLParam(r, "sesiId")

	var sesi model.SesiUjian
	q := h.db.WithContext(r.Context()).Where("siswa_id = ?", claims.UserID)
	if sesiID != "" {
		q = q.Where("id = ?", sesiID)
	} else {
		q = q.Order("updated_at desc")
	}

	if err := q.First(&sesi).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan")
		return
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa status sesi")
		return
	}

	response.OK(w, http.StatusOK, "OK", sesi)
}

type answerInput struct {
	SesiUjianID  string  `json:"sesiUjianId"`
	SoalID       string  `json:"soalId"`
	PilihanID    *string `json:"pilihanId"`
	JawabanEssay *string `json:"jawabanEssay"`
	IsRaguRagu   bool    `json:"isRaguRagu"`
}

func upsertAnswers(tx *gorm.DB, sesiID string, items []answerInput) error {
	now := time.Now()
	rows := make([]model.JawabanSiswa, 0, len(items))
	for _, item := range items {
		rows = append(rows, model.JawabanSiswa{
			ID:           pkg.NewID(),
			SesiUjianID:  sesiID,
			SoalID:       item.SoalID,
			PilihanID:    item.PilihanID,
			JawabanEssay: item.JawabanEssay,
			IsRaguRagu:   item.IsRaguRagu,
			UpdatedAt:    now,
		})
	}
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "sesi_ujian_id"}, {Name: "soal_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"pilihan_id", "jawaban_essay", "is_ragu_ragu", "updated_at"}),
	}).Create(&rows).Error
}

func (h *ExamHandler) SaveAnswer(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUser(r.Context())
	var in answerInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.SesiUjianID == "" || in.SoalID == "" {
		response.Error(w, http.StatusBadRequest, "sesiUjianId dan soalId wajib diisi")
		return
	}

	var sesi model.SesiUjian
	if err := h.db.WithContext(r.Context()).First(&sesi, "id = ? AND siswa_id = ?", in.SesiUjianID, claims.UserID).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan")
		return
	}
	if sesi.Status != model.StatusSesiSedangMengerjakan {
		response.Error(w, http.StatusForbidden, "Sesi ujian tidak aktif")
		return
	}

	if err := upsertAnswers(h.db.WithContext(r.Context()), sesi.ID, []answerInput{in}); err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan jawaban")
		return
	}
	response.OK(w, http.StatusOK, "Jawaban disimpan", nil)
}

func (h *ExamHandler) SaveAnswersBatch(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUser(r.Context())
	var req struct {
		SesiUjianID string        `json:"sesiUjianId"`
		Answers     []answerInput `json:"answers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SesiUjianID == "" || len(req.Answers) == 0 {
		response.Error(w, http.StatusBadRequest, "sesiUjianId dan answers wajib diisi")
		return
	}

	var sesi model.SesiUjian
	if err := h.db.WithContext(r.Context()).First(&sesi, "id = ? AND siswa_id = ?", req.SesiUjianID, claims.UserID).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan")
		return
	}
	if sesi.Status != model.StatusSesiSedangMengerjakan {
		response.Error(w, http.StatusForbidden, "Sesi ujian tidak aktif")
		return
	}

	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		return upsertAnswers(tx, sesi.ID, req.Answers)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan batch jawaban")
		return
	}
	response.OK(w, http.StatusOK, "Batch jawaban disimpan", map[string]int{"saved": len(req.Answers)})
}

func (h *ExamHandler) RecordViolation(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUser(r.Context())
	var req struct {
		SesiUjianID string `json:"sesiUjianId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SesiUjianID == "" {
		response.Error(w, http.StatusBadRequest, "sesiUjianId wajib diisi")
		return
	}

	var sesi model.SesiUjian
	err := h.db.WithContext(r.Context()).
		Preload("Ujian").
		First(&sesi, "id = ? AND siswa_id = ?", req.SesiUjianID, claims.UserID).Error
	if err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan")
		return
	}

	sesi.JumlahPelanggaran++
	if sesi.Ujian != nil && sesi.JumlahPelanggaran >= sesi.Ujian.BatasPelanggaran {
		sesi.Status = model.StatusSesiTerkunci
	}

	if err := h.db.WithContext(r.Context()).Model(&sesi).Updates(map[string]any{
		"jumlah_pelanggaran": sesi.JumlahPelanggaran,
		"status":             sesi.Status,
	}).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mencatat pelanggaran")
		return
	}

	response.OK(w, http.StatusOK, "Pelanggaran dicatat", map[string]any{
		"jumlahPelanggaran": sesi.JumlahPelanggaran,
		"status":            sesi.Status,
	})
}

func (h *ExamHandler) Submit(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUser(r.Context())
	var req struct {
		SesiUjianID string `json:"sesiUjianId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SesiUjianID == "" {
		response.Error(w, http.StatusBadRequest, "sesiUjianId wajib diisi")
		return
	}

	var sesi model.SesiUjian
	err := h.db.WithContext(r.Context()).
		Preload("Ujian").
		First(&sesi, "id = ? AND siswa_id = ?", req.SesiUjianID, claims.UserID).Error
	if err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan")
		return
	}
	if sesi.Status == model.StatusSesiSelesai {
		response.OK(w, http.StatusOK, "Ujian sudah diselesaikan sebelumnya", map[string]any{"sesi": sesi})
		return
	}

	soalList, err := h.getCachedSoal(r.Context(), sesi.Ujian.BankSoalID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat kunci jawaban")
		return
	}

	var answers []model.JawabanSiswa
	_ = h.db.WithContext(r.Context()).Where("sesi_ujian_id = ?", sesi.ID).Find(&answers).Error

	qKeys := make([]pkg.QuestionKey, 0, len(soalList))
	for _, s := range soalList {
		var correctID string
		for _, p := range s.PilihanJawaban {
			if p.IsKunci {
				correctID = p.ID
				break
			}
		}
		qKeys = append(qKeys, pkg.QuestionKey{SoalID: s.ID, CorrectOptID: correctID})
	}

	sAns := make([]pkg.StudentAnswer, 0, len(answers))
	for _, a := range answers {
		sAns = append(sAns, pkg.StudentAnswer{SoalID: a.SoalID, PilihanID: a.PilihanID})
	}

	result := pkg.CalculateExamScore(qKeys, sAns, sesi.Ujian.KKM)
	now := time.Now()
	if err := h.db.WithContext(r.Context()).Model(&sesi).Updates(map[string]any{
		"status":        model.StatusSesiSelesai,
		"waktu_selesai": now,
		"nilai_akhir":   result.Score,
	}).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan nilai ujian")
		return
	}

	payload := map[string]any{"status": model.StatusSesiSelesai}
	if sesi.Ujian.TampilkanNilai {
		payload["result"] = result
	}
	response.OK(w, http.StatusOK, "Ujian berhasil diselesaikan", payload)
}
