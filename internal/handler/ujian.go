package handler

import (
	"backend-test/internal/cache"
	"backend-test/internal/middleware"
	"backend-test/internal/model"
	"backend-test/internal/response"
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
