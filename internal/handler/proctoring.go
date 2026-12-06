package handler

import (
	"backend-test/internal/cache"
	"backend-test/internal/model"
	"backend-test/internal/response"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// ProctoringHandler handles live exam monitoring, session unlocking, time extension, and broadcasts.
type ProctoringHandler struct {
	db    *gorm.DB
	cache *cache.MemoryCache
}

func NewProctoringHandler(db *gorm.DB, cache *cache.MemoryCache) *ProctoringHandler {
	return &ProctoringHandler{db: db, cache: cache}
}

func (h *ProctoringHandler) GetLive(w http.ResponseWriter, r *http.Request) {
	ujianID := chi.URLParam(r, "ujianId")
	var sessions []model.SesiUjian
	q := h.db.WithContext(r.Context()).
		Preload("Siswa", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "nama", "role")
		}).
		Preload("Siswa.SiswaProfile.Kelas").
		Order("updated_at desc")
	if ujianID != "" {
		q = q.Where("ujian_id = ?", ujianID)
	}
	if err := q.Find(&sessions).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat data proctoring")
		return
	}
	response.OK(w, http.StatusOK, "OK", sessions)
}

func (h *ProctoringHandler) UnlockSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SesiUjianID string `json:"sesiUjianId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SesiUjianID == "" {
		response.Error(w, http.StatusBadRequest, "sesiUjianId wajib diisi")
		return
	}
	res := h.db.WithContext(r.Context()).Model(&model.SesiUjian{}).
		Where("id = ?", req.SesiUjianID).
		Updates(map[string]any{
			"status":             model.StatusSesiSedangMengerjakan,
			"jumlah_pelanggaran": 0,
		})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Sesi tidak ditemukan")
		return
	}
	response.OK(w, http.StatusOK, "Sesi dibuka kembali", nil)
}

func (h *ProctoringHandler) ResetLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SesiUjianID string `json:"sesiUjianId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SesiUjianID == "" {
		response.Error(w, http.StatusBadRequest, "sesiUjianId wajib diisi")
		return
	}
	res := h.db.WithContext(r.Context()).Model(&model.SesiUjian{}).
		Where("id = ?", req.SesiUjianID).
		Updates(map[string]any{"ip_address": nil, "user_agent": nil})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Sesi tidak ditemukan")
		return
	}
	response.OK(w, http.StatusOK, "Login sesi direset", nil)
}

func (h *ProctoringHandler) ResetAnswers(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SesiUjianID string `json:"sesiUjianId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SesiUjianID == "" {
		response.Error(w, http.StatusBadRequest, "sesiUjianId wajib diisi")
		return
	}
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.JawabanSiswa{}, "sesi_ujian_id = ?", req.SesiUjianID).Error; err != nil {
			return err
		}
		return tx.Model(&model.SesiUjian{}).
			Where("id = ?", req.SesiUjianID).
			Updates(map[string]any{
				"status":        model.StatusSesiSedangMengerjakan,
				"nilai_akhir":   nil,
				"waktu_selesai": nil,
			}).Error
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mereset jawaban")
		return
	}
	response.OK(w, http.StatusOK, "Jawaban sesi direset", nil)
}

func (h *ProctoringHandler) AddTime(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SesiUjianID string `json:"sesiUjianId"`
		ExtraMenit  int    `json:"extraMenit"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SesiUjianID == "" || req.ExtraMenit <= 0 {
		response.Error(w, http.StatusBadRequest, "sesiUjianId dan extraMenit > 0 wajib diisi")
		return
	}
	res := h.db.WithContext(r.Context()).Model(&model.SesiUjian{}).
		Where("id = ?", req.SesiUjianID).
		Update("sisa_waktu_detik", gorm.Expr("COALESCE(sisa_waktu_detik, 0) + ?", req.ExtraMenit*60))
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Sesi tidak ditemukan")
		return
	}
	response.OK(w, http.StatusOK, "Waktu tambahan diberikan", nil)
}

func (h *ProctoringHandler) Warn(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SiswaID string `json:"siswaId"`
		Pesan   string `json:"pesan"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SiswaID == "" || req.Pesan == "" {
		response.Error(w, http.StatusBadRequest, "siswaId dan pesan wajib diisi")
		return
	}
	h.cache.Set("warn:"+req.SiswaID, map[string]any{
		"pesan":     req.Pesan,
		"createdAt": time.Now(),
	}, 5*time.Minute)
	response.OK(w, http.StatusOK, "Peringatan dikirim", nil)
}

func (h *ProctoringHandler) Broadcast(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Pesan string `json:"pesan"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Pesan == "" {
		response.Error(w, http.StatusBadRequest, "pesan wajib diisi")
		return
	}
	h.cache.Set("broadcast:active", map[string]any{
		"pesan":     req.Pesan,
		"createdAt": time.Now(),
	}, 30*time.Minute)
	response.OK(w, http.StatusOK, "Broadcast dikirim", nil)
}

func (h *ProctoringHandler) GetActiveBroadcast(w http.ResponseWriter, r *http.Request) {
	val, ok := h.cache.Get("broadcast:active")
	if !ok {
		response.OK(w, http.StatusOK, "Tidak ada broadcast aktif", nil)
		return
	}
	response.OK(w, http.StatusOK, "OK", val)
}
