package handler

import (
	"backend-test/internal/model"
	"backend-test/internal/response"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// NilaiHandler provides exam scores, session answer details, and question analysis.
type NilaiHandler struct {
	db *gorm.DB
}

func NewNilaiHandler(db *gorm.DB) *NilaiHandler {
	return &NilaiHandler{db: db}
}

func (h *NilaiHandler) List(w http.ResponseWriter, r *http.Request) {
	ujianID := chi.URLParam(r, "ujianId")
	var sessions []model.SesiUjian
	q := h.db.WithContext(r.Context()).
		Preload("Siswa", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "nama")
		}).
		Preload("Siswa.SiswaProfile.Kelas").
		Preload("Ujian", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "judul", "kkm")
		}).
		Where("status = ?", model.StatusSesiSelesai).
		Order("nilai_akhir desc")
	if ujianID != "" {
		q = q.Where("ujian_id = ?", ujianID)
	}
	if err := q.Find(&sessions).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data nilai")
		return
	}
	response.OK(w, http.StatusOK, "OK", sessions)
}

func (h *NilaiHandler) Detail(w http.ResponseWriter, r *http.Request) {
	sesiID := chi.URLParam(r, "sesiId")
	var sesi model.SesiUjian
	err := h.db.WithContext(r.Context()).
		Preload("Siswa", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "nama")
		}).
		Preload("JawabanList.Soal.PilihanJawaban").
		Preload("JawabanList.Pilihan").
		First(&sesi, "id = ?", sesiID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(w, http.StatusNotFound, "Sesi tidak ditemukan")
		return
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil detail jawaban")
		return
	}
	response.OK(w, http.StatusOK, "OK", sesi)
}

func (h *NilaiHandler) AnalisisSoal(w http.ResponseWriter, r *http.Request) {
	ujianID := chi.URLParam(r, "ujianId")
	soalID := chi.URLParam(r, "soalId")

	var soal model.Soal
	if err := h.db.WithContext(r.Context()).Preload("PilihanJawaban").First(&soal, "id = ?", soalID).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Soal tidak ditemukan")
		return
	}

	var totalDijawab, benar int64
	h.db.WithContext(r.Context()).
		Model(&model.JawabanSiswa{}).
		Joins("JOIN sesi_ujian su ON su.id = jawaban_siswa.sesi_ujian_id").
		Where("su.ujian_id = ? AND jawaban_siswa.soal_id = ?", ujianID, soalID).
		Count(&totalDijawab)

	var kunciID string
	for _, p := range soal.PilihanJawaban {
		if p.IsKunci {
			kunciID = p.ID
			break
		}
	}
	if kunciID != "" {
		h.db.WithContext(r.Context()).
			Model(&model.JawabanSiswa{}).
			Joins("JOIN sesi_ujian su ON su.id = jawaban_siswa.sesi_ujian_id").
			Where("su.ujian_id = ? AND jawaban_siswa.soal_id = ? AND jawaban_siswa.pilihan_id = ?", ujianID, soalID, kunciID).
			Count(&benar)
	}

	response.OK(w, http.StatusOK, "OK", map[string]any{
		"soal":         soal,
		"totalDijawab": totalDijawab,
		"totalBenar":   benar,
	})
}
