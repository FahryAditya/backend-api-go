package handler

import (
	"backend-test/app/model"
	"backend-test/app/pkg"
	"backend-test/app/response"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// SiswaHandler manages student accounts and bulk imports.
type SiswaHandler struct {
	db *gorm.DB
}

func NewSiswaHandler(db *gorm.DB) *SiswaHandler {
	return &SiswaHandler{db: db}
}

func (h *SiswaHandler) List(w http.ResponseWriter, r *http.Request) {
	var users []model.User
	err := h.db.WithContext(r.Context()).
		Preload("SiswaProfile.Kelas").
		Where("role = ?", model.RoleSiswa).
		Order("nama asc").
		Find(&users).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data siswa")
		return
	}
	response.OK(w, http.StatusOK, "OK", users)
}

type importStudentItem struct {
	Username     string              `json:"username"`
	Nama         string              `json:"nama"`
	Password     string              `json:"password"`
	NISN         *string             `json:"nisn"`
	JenisKelamin *model.JenisKelamin `json:"jenisKelamin"`
	KelasID      string              `json:"kelasId"`
}

func (h *SiswaHandler) ImportBulk(w http.ResponseWriter, r *http.Request) {
	var items []importStudentItem
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil || len(items) == 0 {
		response.Error(w, http.StatusBadRequest, "Array data siswa tidak valid")
		return
	}

	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			pwd := item.Password
			if pwd == "" {
				pwd = "siswa123"
			}
			hash, err := pkg.HashPassword(pwd)
			if err != nil {
				return err
			}
			u := model.User{
				Username: item.Username,
				Nama:     item.Nama,
				Password: hash,
				Role:     model.RoleSiswa,
				IsActive: true,
				SiswaProfile: &model.SiswaProfile{
					NISN:         item.NISN,
					JenisKelamin: item.JenisKelamin,
					KelasID:      item.KelasID,
				},
			}
			if err := tx.Create(&u).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal import siswa (pastikan username/NISN unik dan kelasId valid)")
		return
	}
	response.OK(w, http.StatusCreated, "Import siswa berhasil", map[string]int{"imported": len(items)})
}

func (h *SiswaHandler) ParseExcel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FileBase64 string `json:"fileBase64"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.FileBase64 == "" {
		response.Error(w, http.StatusBadRequest, "File Excel tidak valid.")
		return
	}

	parsed, err := pkg.ParseExcelStudents(req.FileBase64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(w, http.StatusOK, "Berhasil membaca data siswa dari Excel", parsed)
}

func (h *SiswaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res := h.db.WithContext(r.Context()).Where("id = ? AND role = ?", id, model.RoleSiswa).Delete(&model.User{})
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus siswa")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Siswa tidak ditemukan")
		return
	}
	response.OK(w, http.StatusOK, "Siswa dihapus", nil)
}
