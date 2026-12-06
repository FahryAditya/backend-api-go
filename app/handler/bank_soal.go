package handler

import (
	"backend-test/app/cache"
	"backend-test/app/middleware"
	"backend-test/app/model"
	"backend-test/app/pkg"
	"backend-test/app/response"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// BankSoalHandler manages question banks and questions.
type BankSoalHandler struct {
	db    *gorm.DB
	cache *cache.MemoryCache
}

func NewBankSoalHandler(db *gorm.DB, cache *cache.MemoryCache) *BankSoalHandler {
	return &BankSoalHandler{db: db, cache: cache}
}

func (h *BankSoalHandler) invalidateSoalCache(bankID string) {
	if h.cache != nil && bankID != "" {
		h.cache.Delete("banksoal:soal:" + bankID)
	}
}

func (h *BankSoalHandler) List(w http.ResponseWriter, r *http.Request) {
	var banks []model.BankSoal
	err := h.db.WithContext(r.Context()).
		Preload("Mapel").
		Preload("Pembuat", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username", "nama", "role")
		}).
		Order("created_at desc").
		Find(&banks).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil bank soal")
		return
	}
	response.OK(w, http.StatusOK, "OK", banks)
}

type bankSoalInput struct {
	Kode      string  `json:"kode"`
	Judul     string  `json:"judul"`
	Deskripsi *string `json:"deskripsi"`
	MapelID   string  `json:"mapelId"`
}

func (h *BankSoalHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUser(r.Context())
	var input bankSoalInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if input.Kode == "" || input.Judul == "" || input.MapelID == "" {
		response.Error(w, http.StatusBadRequest, "kode, judul, dan mapelId wajib diisi")
		return
	}

	bank := model.BankSoal{
		Kode:      input.Kode,
		Judul:     input.Judul,
		Deskripsi: input.Deskripsi,
		MapelID:   input.MapelID,
		PembuatID: claims.UserID,
	}
	if err := h.db.WithContext(r.Context()).Create(&bank).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal membuat bank soal")
		return
	}
	response.OK(w, http.StatusCreated, "Bank soal dibuat", bank)
}

func (h *BankSoalHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input bankSoalInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	var bank model.BankSoal
	if err := h.db.WithContext(r.Context()).First(&bank, "id = ?", id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(w, http.StatusNotFound, "Bank soal tidak ditemukan")
		return
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil bank soal")
		return
	}

	if input.Kode != "" {
		bank.Kode = input.Kode
	}
	if input.Judul != "" {
		bank.Judul = input.Judul
	}
	if input.Deskripsi != nil {
		bank.Deskripsi = input.Deskripsi
	}
	if input.MapelID != "" {
		bank.MapelID = input.MapelID
	}

	if err := h.db.WithContext(r.Context()).Save(&bank).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal memperbarui bank soal")
		return
	}
	response.OK(w, http.StatusOK, "Bank soal diperbarui", bank)
}

func (h *BankSoalHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res := h.db.WithContext(r.Context()).Delete(&model.BankSoal{}, "id = ?", id)
	if res.Error != nil {
		response.Error(w, http.StatusBadRequest, "Bank soal masih dipakai ujian atau gagal dihapus")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Bank soal tidak ditemukan")
		return
	}
	response.OK(w, http.StatusOK, "Bank soal dihapus", nil)
}

func (h *BankSoalHandler) GetSoal(w http.ResponseWriter, r *http.Request) {
	bankID := chi.URLParam(r, "id")
	var soalList []model.Soal
	err := h.db.WithContext(r.Context()).
		Preload("PilihanJawaban", func(db *gorm.DB) *gorm.DB {
			return db.Order("label asc")
		}).
		Where("bank_soal_id = ?", bankID).
		Order("nomor_urut asc").
		Find(&soalList).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil daftar soal")
		return
	}
	response.OK(w, http.StatusOK, "OK", soalList)
}

type pilihanInput struct {
	Label     string  `json:"label"`
	Teks      string  `json:"teks"`
	GambarURL *string `json:"gambarUrl"`
	IsKunci   bool    `json:"isKunci"`
}

type soalInput struct {
	NomorUrut      int            `json:"nomorUrut"`
	TipeSoal       model.TipeSoal `json:"tipeSoal"`
	Pertanyaan     string         `json:"pertanyaan"`
	GambarURL      *string        `json:"gambarUrl"`
	AudioURL       *string        `json:"audioUrl"`
	BobotNilai     float64        `json:"bobotNilai"`
	PilihanJawaban []pilihanInput `json:"pilihanJawaban"`
}

func buildSoalModel(bankID string, input soalInput) model.Soal {
	tipe := input.TipeSoal
	if tipe == "" {
		tipe = model.TipeSoalPilihanGanda
	}
	bobot := input.BobotNilai
	if bobot <= 0 {
		bobot = 1.0
	}
	nomor := input.NomorUrut
	if nomor <= 0 {
		nomor = 1
	}

	pilihan := make([]model.PilihanJawaban, 0, len(input.PilihanJawaban))
	for _, p := range input.PilihanJawaban {
		pilihan = append(pilihan, model.PilihanJawaban{
			Label:     p.Label,
			Teks:      p.Teks,
			GambarURL: p.GambarURL,
			IsKunci:   p.IsKunci,
		})
	}

	return model.Soal{
		BankSoalID:     bankID,
		NomorUrut:      nomor,
		TipeSoal:       tipe,
		Pertanyaan:     input.Pertanyaan,
		GambarURL:      input.GambarURL,
		AudioURL:       input.AudioURL,
		BobotNilai:     bobot,
		PilihanJawaban: pilihan,
	}
}

func (h *BankSoalHandler) AddSoal(w http.ResponseWriter, r *http.Request) {
	bankID := chi.URLParam(r, "id")
	var input soalInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	if input.Pertanyaan == "" {
		response.Error(w, http.StatusBadRequest, "Pertanyaan wajib diisi")
		return
	}

	soal := buildSoalModel(bankID, input)
	if err := h.db.WithContext(r.Context()).Create(&soal).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal menambah soal")
		return
	}
	h.invalidateSoalCache(bankID)
	response.OK(w, http.StatusCreated, "Soal ditambahkan", soal)
}

func (h *BankSoalHandler) ImportSoalBulk(w http.ResponseWriter, r *http.Request) {
	bankID := chi.URLParam(r, "id")
	var inputs []soalInput
	if err := json.NewDecoder(r.Body).Decode(&inputs); err != nil || len(inputs) == 0 {
		response.Error(w, http.StatusBadRequest, "Array soal tidak valid")
		return
	}

	soalList := make([]model.Soal, 0, len(inputs))
	for i, in := range inputs {
		if in.NomorUrut <= 0 {
			in.NomorUrut = i + 1
		}
		soalList = append(soalList, buildSoalModel(bankID, in))
	}

	if err := h.db.WithContext(r.Context()).Create(&soalList).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal import soal massal")
		return
	}
	h.invalidateSoalCache(bankID)
	response.OK(w, http.StatusCreated, "Import soal berhasil", map[string]int{"imported": len(soalList)})
}

func (h *BankSoalHandler) UpdateSoal(w http.ResponseWriter, r *http.Request) {
	soalID := chi.URLParam(r, "soalId")
	var input soalInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	var updatedBankID string
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var soal model.Soal
		if err := tx.First(&soal, "id = ?", soalID).Error; err != nil {
			return err
		}
		updatedBankID = soal.BankSoalID
		if input.Pertanyaan != "" {
			soal.Pertanyaan = input.Pertanyaan
		}
		if input.TipeSoal != "" {
			soal.TipeSoal = input.TipeSoal
		}
		if input.NomorUrut > 0 {
			soal.NomorUrut = input.NomorUrut
		}
		if input.BobotNilai > 0 {
			soal.BobotNilai = input.BobotNilai
		}
		if err := tx.Save(&soal).Error; err != nil {
			return err
		}
		if len(input.PilihanJawaban) > 0 {
			if err := tx.Delete(&model.PilihanJawaban{}, "soal_id = ?", soalID).Error; err != nil {
				return err
			}
			opts := make([]model.PilihanJawaban, 0, len(input.PilihanJawaban))
			for _, p := range input.PilihanJawaban {
				opts = append(opts, model.PilihanJawaban{
					SoalID:    soalID,
					Label:     p.Label,
					Teks:      p.Teks,
					GambarURL: p.GambarURL,
					IsKunci:   p.IsKunci,
				})
			}
			if err := tx.Create(&opts).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(w, http.StatusNotFound, "Soal tidak ditemukan")
		return
	}
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal memperbarui soal")
		return
	}
	h.invalidateSoalCache(updatedBankID)
	response.OK(w, http.StatusOK, "Soal diperbarui", nil)
}

func (h *BankSoalHandler) DeleteSoal(w http.ResponseWriter, r *http.Request) {
	soalID := chi.URLParam(r, "soalId")
	var soal model.Soal
	_ = h.db.WithContext(r.Context()).Select("id", "bank_soal_id").First(&soal, "id = ?", soalID).Error
	res := h.db.WithContext(r.Context()).Delete(&model.Soal{}, "id = ?", soalID)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus soal")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Soal tidak ditemukan")
		return
	}
	h.invalidateSoalCache(soal.BankSoalID)
	response.OK(w, http.StatusOK, "Soal dihapus", nil)
}

func (h *BankSoalHandler) ParseWord(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FileBase64    string  `json:"fileBase64"`
		RawText       string  `json:"rawText"`
		DefaultPoints float64 `json:"defaultPoints"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	var extracted string
	var err error
	if req.FileBase64 != "" {
		extracted, err = pkg.ExtractTextFromDocxBase64(req.FileBase64)
		if err != nil {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
	} else if req.RawText != "" {
		extracted = req.RawText
	} else {
		response.Error(w, http.StatusBadRequest, "Upload file .docx atau tempel teks soal dari Word terlebih dahulu.")
		return
	}

	parsed := pkg.ParseWordQuestions(extracted, req.DefaultPoints)
	if len(parsed.Questions) == 0 {
		response.JSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Tidak ada butir soal pilihan ganda yang terdeteksi. Pastikan format nomor soal (1. ...) dan pilihan (A. ... B. ...) sesuai.",
			"data":    parsed,
		})
		return
	}

	response.OK(w, http.StatusOK, "Berhasil membaca soal dari dokumen Word.", parsed)
}
