package handler

import (
	"backend-test/app/model"
	"backend-test/app/response"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/xuri/excelize/v2"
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

func (h *NilaiHandler) ExportExcel(w http.ResponseWriter, r *http.Request) {
	ujianID := chi.URLParam(r, "ujianId")

	var targetExam model.Ujian
	var err error
	if ujianID != "" {
		err = h.db.WithContext(r.Context()).Preload("Mapel").First(&targetExam, "id = ?", ujianID).Error
	} else {
		err = h.db.WithContext(r.Context()).Preload("Mapel").Order("created_at desc").First(&targetExam).Error
	}

	examTitle := "Penilaian Akhir Semester CBT"
	kkm := 75.0
	if err == nil {
		examTitle = targetExam.Judul
		kkm = targetExam.KKM
	}

	var sessions []model.SesiUjian
	q := h.db.WithContext(r.Context()).
		Preload("Siswa", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "nama")
		}).
		Preload("Siswa.SiswaProfile.Kelas").
		Preload("JawabanList.Pilihan").
		Order("nilai_akhir desc")
	if err == nil {
		q = q.Where("ujian_id = ?", targetExam.ID)
	}
	if err := q.Find(&sessions).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data nilai untuk ekspor")
		return
	}

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	sheet := "Rekapitulasi Nilai"
	_ = f.SetSheetName("Sheet1", sheet)

	_ = f.MergeCell(sheet, "A1", "H1")
	_ = f.SetCellValue(sheet, "A1", "LAPORAN HASIL REKAPITULASI NILAI UJIAN")
	_ = f.MergeCell(sheet, "A2", "H2")
	_ = f.SetCellValue(sheet, "A2", examTitle)
	_ = f.MergeCell(sheet, "A3", "H3")
	_ = f.SetCellValue(sheet, "A3", fmt.Sprintf("Nilai KKM: %.1f | Tanggal Ekspor: %s", kkm, time.Now().Format("02-01-2006 15:04")))

	headers := []string{"No.", "Nama Siswa", "Kelas", "Jawaban Benar", "Jawaban Salah", "Nilai Akhir", "KKM", "Status Ketuntasan"}
	for col, hText := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 5)
		_ = f.SetCellValue(sheet, cell, hText)
	}

	for i, s := range sessions {
		row := i + 6
		namaSiswa := "-"
		kelasNama := "-"
		if s.Siswa != nil {
			namaSiswa = s.Siswa.Nama
			if s.Siswa.SiswaProfile != nil && s.Siswa.SiswaProfile.Kelas != nil {
				kelasNama = s.Siswa.SiswaProfile.Kelas.Nama
			}
		}

		var benar, salah int
		for _, j := range s.JawabanList {
			if j.Pilihan != nil {
				if j.Pilihan.IsKunci {
					benar++
				} else {
					salah++
				}
			}
		}

		nilai := 0.0
		if s.NilaiAkhir != nil {
			nilai = *s.NilaiAkhir
		}
		status := "BELUM TUNTAS"
		if nilai >= kkm {
			status = "TUNTAS"
		}

		vals := []any{i + 1, namaSiswa, kelasNama, benar, salah, nilai, kkm, status}
		for col, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="rekap-nilai-cbt.xlsx"`)
	if err := f.Write(w); err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menulis file Excel")
	}
}
