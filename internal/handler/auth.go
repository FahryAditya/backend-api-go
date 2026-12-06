package handler

import (
	"backend-test/internal/middleware"
	"backend-test/internal/model"
	"backend-test/internal/pkg"
	"backend-test/internal/response"
	"encoding/json"
	"net/http"
	"strings"

	"gorm.io/gorm"
)

// AuthHandler handles login, student entry, and current-user endpoints.
type AuthHandler struct {
	db        *gorm.DB
	jwtSecret string
}

func NewAuthHandler(db *gorm.DB, jwtSecret string) *AuthHandler {
	return &AuthHandler{db: db, jwtSecret: jwtSecret}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		response.Error(w, http.StatusBadRequest, "Username dan password wajib diisi")
		return
	}

	var user model.User
	err := h.db.WithContext(r.Context()).
		Preload("SiswaProfile").
		Where("username = ?", req.Username).
		First(&user).Error
	if err != nil || !user.IsActive || !pkg.VerifyPassword(user.Password, req.Password) {
		response.Error(w, http.StatusUnauthorized, "Username atau password salah")
		return
	}

	var kelasID string
	if user.SiswaProfile != nil {
		kelasID = user.SiswaProfile.KelasID
	}

	token, err := pkg.SignToken(h.jwtSecret, pkg.JwtClaims{
		UserID:   user.ID,
		Username: user.Username,
		Nama:     user.Nama,
		Role:     string(user.Role),
		KelasID:  kelasID,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal membuat token")
		return
	}

	response.OK(w, http.StatusOK, "Login berhasil", map[string]any{
		"token": token,
		"user": map[string]any{
			"id":       user.ID,
			"username": user.Username,
			"nama":     user.Nama,
			"role":     user.Role,
			"kelasId":  kelasID,
		},
	})
}

type studentEnterRequest struct {
	Username string `json:"username"`
	NISN     string `json:"nisn"`
	KelasID  string `json:"kelasId"`
}

func (h *AuthHandler) StudentEnter(w http.ResponseWriter, r *http.Request) {
	var req studentEnterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	var user model.User
	query := h.db.WithContext(r.Context()).
		Preload("SiswaProfile").
		Where("role = ? AND is_active = ?", model.RoleSiswa, true)

	switch {
	case strings.TrimSpace(req.Username) != "":
		query = query.Where("username = ?", strings.TrimSpace(req.Username))
	case strings.TrimSpace(req.NISN) != "":
		query = query.Joins("JOIN siswa_profiles sp ON sp.user_id = users.id").
			Where("sp.nisn = ?", strings.TrimSpace(req.NISN))
	default:
		response.Error(w, http.StatusBadRequest, "Username atau NISN wajib diisi")
		return
	}

	if err := query.First(&user).Error; err != nil || user.SiswaProfile == nil {
		response.Error(w, http.StatusUnauthorized, "Siswa tidak ditemukan")
		return
	}
	if req.KelasID != "" && user.SiswaProfile.KelasID != req.KelasID {
		response.Error(w, http.StatusUnauthorized, "Siswa tidak terdaftar di kelas tersebut")
		return
	}

	token, err := pkg.SignToken(h.jwtSecret, pkg.JwtClaims{
		UserID:   user.ID,
		Username: user.Username,
		Nama:     user.Nama,
		Role:     string(user.Role),
		KelasID:  user.SiswaProfile.KelasID,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal membuat token")
		return
	}

	response.OK(w, http.StatusOK, "Berhasil masuk sebagai siswa", map[string]any{
		"token": token,
		"user": map[string]any{
			"id":       user.ID,
			"username": user.Username,
			"nama":     user.Nama,
			"role":     user.Role,
			"kelasId":  user.SiswaProfile.KelasID,
		},
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUser(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "Tidak terautentikasi")
		return
	}
	response.OK(w, http.StatusOK, "OK", claims)
}
