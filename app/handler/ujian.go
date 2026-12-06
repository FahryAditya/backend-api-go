package handler

import (
	"backend-test/app/cache"
	"backend-test/app/middleware"
	"backend-test/app/model"
	"backend-test/app/response"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

const tokenRotationDuration = 10 * time.Minute

// UjianHandler manages exams, classes, and exam tokens.
type UjianHandler struct {
	db    *gorm.DB
	cache *cache.MemoryCache
}

func NewUjianHandler(db *gorm.DB, cache *cache.MemoryCache) *UjianHandler {
	return &UjianHandler{db: db, cache: cache}
}

func generateToken(prefix string) string {
	return fmt.Sprintf("%s-%04d", prefix, 1000+rand.IntN(9000))
}

func (h *UjianHandler) List(w http.ResponseWriter, r *http.Request) {
	var exams []model.Ujian
	err := h.db.WithContext(r.Context()).
		Preload("Mapel").
		Preload("BankSoal").
		Preload("TargetKelas.Kelas").
		Order("created_at desc").
		Find(&exams).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil daftar ujian")
		return
	}

	claims := middleware.GetUser(r.Context())
	canSeeToken := claims != nil && (claims.Role == string(model.RoleAdmin) || claims.Role == string(model.RoleGuru))

	now := time.Now()
	for i := range exams {
		if exams[i].Status == model.StatusUjianAktif && exams[i].AutoRotateToken {
			if exams[i].Token == nil || now.Sub(exams[i].TokenUpdatedAt) >= tokenRotationDuration {
				next := generateToken("CBT")
				exams[i].Token = &next
				exams[i].TokenUpdatedAt = now
				_ = h.db.WithContext(r.Context()).Model(&model.Ujian{}).
					Where("id = ?", exams[i].ID).
					Updates(map[string]any{"token": next, "token_updated_at": now}).Error
			}
		}
		if !canSeeToken {
			exams[i].Token = nil
		}
	}

	response.OK(w, http.StatusOK, "OK", exams)
}

type createExamInput struct {
	Judul            string   `json:"judul"`
	Deskripsi        *string  `json:"deskripsi"`
	MapelID          string   `json:"mapelId"`
	BankSoalID       string   `json:"bankSoalId"`
	Token            *string  `json:"token"`
	AutoRotateToken  *bool    `json:"autoRotateToken"`
	DurasiMenit      int      `json:"durasiMenit"`
	WaktuMulai       string   `json:"waktuMulai"`
	WaktuSelesai     string   `json:"waktuSelesai"`
	AcakSoal         bool     `json:"acakSoal"`
	AcakOpsi         bool     `json:"acakOpsi"`
	TampilkanNilai   bool     `json:"tampilkanNilai"`
	KKM              float64  `json:"kkm"`
	BatasPelanggaran int      `json:"batasPelanggaran"`
	KelasIDs         []string `json:"kelasIds"`
}

func (h *UjianHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in createExamInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if in.Judul == "" || in.MapelID == "" || in.BankSoalID == "" {
		response.Error(w, http.StatusBadRequest, "judul, mapelId, dan bankSoalId wajib diisi")
		return
	}

	now := time.Now()
	mulai := now
	if in.WaktuMulai != "" {
		if t, err := time.Parse(time.RFC3339, in.WaktuMulai); err == nil {
			mulai = t
		}
	}
	selesai := mulai.Add(24 * time.Hour)
	if in.WaktuSelesai != "" {
		if t, err := time.Parse(time.RFC3339, in.WaktuSelesai); err == nil {
			selesai = t
		}
	}

	durasi := in.DurasiMenit
	if durasi <= 0 {
		durasi = 60
	}
	kkm := in.KKM
	if kkm <= 0 {
		kkm = 75
	}
	batas := in.BatasPelanggaran
	if batas <= 0 {
		batas = 3
	}
	autoRotate := true
	if in.AutoRotateToken != nil {
		autoRotate = *in.AutoRotateToken
	}

	tok := in.Token
	if tok == nil || *tok == "" {
		gen := generateToken("CBT")
		tok = &gen
	}

	targets := make([]model.UjianKelas, 0, len(in.KelasIDs))
	for _, kid := range in.KelasIDs {
		targets = append(targets, model.UjianKelas{KelasID: kid})
	}

	ujian := model.Ujian{
		Judul:            in.Judul,
		Deskripsi:        in.Deskripsi,
		MapelID:          in.MapelID,
		BankSoalID:       in.BankSoalID,
		Token:            tok,
		TokenUpdatedAt:   now,
		AutoRotateToken:  autoRotate,
		DurasiMenit:      durasi,
		WaktuMulai:       mulai,
		WaktuSelesai:     selesai,
		AcakSoal:         in.AcakSoal,
		AcakOpsi:         in.AcakOpsi,
		TampilkanNilai:   in.TampilkanNilai,
		KKM:              kkm,
		BatasPelanggaran: batas,
		Status:           model.StatusUjianDraft,
		TargetKelas:      targets,
	}

	if err := h.db.WithContext(r.Context()).Create(&ujian).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal membuat ujian")
		return
	}
	response.OK(w, http.StatusCreated, "Ujian dibuat", ujian)
}

func (h *UjianHandler) StartExamBank(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res := h.db.WithContext(r.Context()).Model(&model.Ujian{}).
		Where("id = ?", id).
		Update("status", model.StatusUjianAktif)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan")
		return
	}
	h.cache.Delete("ujian:" + id)
	response.OK(w, http.StatusOK, "Ujian diaktifkan", nil)
}

func (h *UjianHandler) FinishExamBank(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res := h.db.WithContext(r.Context()).Model(&model.Ujian{}).
		Where("id = ?", id).
		Update("status", model.StatusUjianSelesai)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan")
		return
	}
	h.cache.Delete("ujian:" + id)
	response.OK(w, http.StatusOK, "Ujian diselesaikan", nil)
}

func (h *UjianHandler) RegenerateToken(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	next := generateToken("CBT")
	now := time.Now()
	res := h.db.WithContext(r.Context()).Model(&model.Ujian{}).
		Where("id = ?", id).
		Updates(map[string]any{"token": next, "token_updated_at": now})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan")
		return
	}
	h.cache.Delete("ujian:" + id)
	response.OK(w, http.StatusOK, "Token diperbarui", map[string]any{"token": next, "tokenUpdatedAt": now})
}

func (h *UjianHandler) UpdateKKM(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		KKM float64 `json:"kkm"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.KKM <= 0 {
		response.Error(w, http.StatusBadRequest, "Nilai KKM tidak valid")
		return
	}
	res := h.db.WithContext(r.Context()).Model(&model.Ujian{}).Where("id = ?", id).Update("kkm", body.KKM)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan")
		return
	}
	response.OK(w, http.StatusOK, "KKM diperbarui", nil)
}

func (h *UjianHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res := h.db.WithContext(r.Context()).Delete(&model.Ujian{}, "id = ?", id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus ujian")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan")
		return
	}
	h.cache.Delete("ujian:" + id)
	response.OK(w, http.StatusOK, "Ujian dihapus", nil)
}

func (h *UjianHandler) GetClasses(w http.ResponseWriter, r *http.Request) {
	var classes []model.Kelas
	if err := h.db.WithContext(r.Context()).Order("tingkat asc, nama asc").Find(&classes).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data kelas")
		return
	}
	response.OK(w, http.StatusOK, "OK", classes)
}

func (h *UjianHandler) AddClass(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nama    string  `json:"nama"`
		Tingkat int     `json:"tingkat"`
		Jurusan *string `json:"jurusan"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Nama == "" {
		response.Error(w, http.StatusBadRequest, "nama kelas wajib diisi")
		return
	}
	if in.Tingkat <= 0 {
		in.Tingkat = 10
	}
	kelas := model.Kelas{Nama: in.Nama, Tingkat: in.Tingkat, Jurusan: in.Jurusan}
	if err := h.db.WithContext(r.Context()).Create(&kelas).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			response.Error(w, http.StatusConflict, "Nama kelas sudah ada")
			return
		}
		response.Error(w, http.StatusBadRequest, "Gagal menambah kelas")
		return
	}
	response.OK(w, http.StatusCreated, "Kelas dibuat", kelas)
}

func (h *UjianHandler) GetCleanupSummary(w http.ResponseWriter, r *http.Request) {
	ujianID := r.URL.Query().Get("ujianId")
	bankSoalID := r.URL.Query().Get("bankSoalId")

	var sesiCount, jawabanCount, siswaCount, kelasCount, emptyKelasCount, soalCount int64
	sesiQ := h.db.WithContext(r.Context()).Model(&model.SesiUjian{})
	if ujianID != "" {
		sesiQ = sesiQ.Where("ujian_id = ?", ujianID)
	}
	sesiQ.Count(&sesiCount)

	jawQ := h.db.WithContext(r.Context()).Model(&model.JawabanSiswa{})
	if ujianID != "" {
		jawQ = jawQ.Joins("JOIN sesi_ujian su ON su.id = jawaban_siswa.sesi_ujian_id").Where("su.ujian_id = ?", ujianID)
	}
	jawQ.Count(&jawabanCount)

	h.db.WithContext(r.Context()).Model(&model.User{}).Where("role = ?", model.RoleSiswa).Count(&siswaCount)
	h.db.WithContext(r.Context()).Model(&model.Kelas{}).Count(&kelasCount)
	h.db.WithContext(r.Context()).Model(&model.Kelas{}).
		Where("NOT EXISTS (SELECT 1 FROM siswa_profiles sp WHERE sp.kelas_id = kelas.id)").
		Count(&emptyKelasCount)

	soalQ := h.db.WithContext(r.Context()).Model(&model.Soal{})
	if bankSoalID != "" {
		soalQ = soalQ.Where("bank_soal_id = ?", bankSoalID)
	}
	soalQ.Count(&soalCount)

	response.OK(w, http.StatusOK, "OK", map[string]int64{
		"sesiCount":       sesiCount,
		"jawabanCount":    jawabanCount,
		"siswaCount":      siswaCount,
		"kelasCount":      kelasCount,
		"emptyKelasCount": emptyKelasCount,
		"soalCount":       soalCount,
	})
}

func (h *UjianHandler) CleanupData(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Targets    []string `json:"targets"`
		UjianID    string   `json:"ujianId"`
		BankSoalID string   `json:"bankSoalId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Targets) == 0 {
		response.Error(w, http.StatusBadRequest, "Pilih minimal 1 kategori data yang akan dibersihkan.")
		return
	}

	targetSet := make(map[string]bool, len(req.Targets))
	for _, t := range req.Targets {
		targetSet[t] = true
	}

	summary := map[string]int64{
		"sessions":  0,
		"students":  0,
		"classes":   0,
		"questions": 0,
	}

	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if targetSet["sessions"] {
			q := tx.Where("1 = 1")
			if req.UjianID != "" {
				q = tx.Where("ujian_id = ?", req.UjianID)
			}
			res := q.Delete(&model.SesiUjian{})
			if res.Error != nil {
				return res.Error
			}
			summary["sessions"] = res.RowsAffected
		}

		if targetSet["students"] {
			res := tx.Where("role = ?", model.RoleSiswa).Delete(&model.User{})
			if res.Error != nil {
				return res.Error
			}
			summary["students"] = res.RowsAffected
		}

		if targetSet["classes"] {
			var emptyIDs []string
			if err := tx.Model(&model.Kelas{}).
				Where("NOT EXISTS (SELECT 1 FROM siswa_profiles sp WHERE sp.kelas_id = kelas.id)").
				Pluck("id", &emptyIDs).Error; err != nil {
				return err
			}
			if len(emptyIDs) > 0 {
				if err := tx.Where("kelas_id IN ?", emptyIDs).Delete(&model.UjianKelas{}).Error; err != nil {
					return err
				}
				res := tx.Where("id IN ?", emptyIDs).Delete(&model.Kelas{})
				if res.Error != nil {
					return res.Error
				}
				summary["classes"] = res.RowsAffected
			}
		}

		if targetSet["questions"] {
			q := tx.Where("1 = 1")
			if req.BankSoalID != "" {
				q = tx.Where("bank_soal_id = ?", req.BankSoalID)
			}
			res := q.Delete(&model.Soal{})
			if res.Error != nil {
				return res.Error
			}
			summary["questions"] = res.RowsAffected
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal membersihkan data.")
		return
	}

	if targetSet["questions"] && req.BankSoalID != "" && h.cache != nil {
		h.cache.Delete("banksoal:soal:" + req.BankSoalID)
	}
	response.OK(w, http.StatusOK, "Pembersihan data selesai.", summary)
}
