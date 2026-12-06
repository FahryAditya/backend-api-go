package middleware

import (
	"backend-test/internal/pkg"
	"backend-test/internal/response"
	"context"
	"net/http"
	"slices"
	"strings"
)

type contextKey string

const userContextKey contextKey = "auth_user"

// Auth validates the Bearer JWT token and injects JwtClaims into request context.
func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, "Akses ditolak: Token autentikasi tidak ditemukan")
				return
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := pkg.VerifyToken(jwtSecret, tokenStr)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Akses ditolak: Token tidak valid atau telah kedaluwarsa")
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole restricts access to users holding one of the allowed roles.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUser(r.Context())
			if claims == nil {
				response.Error(w, http.StatusUnauthorized, "Akses ditolak: User belum terautentikasi")
				return
			}
			if !slices.Contains(roles, claims.Role) {
				response.Error(w, http.StatusForbidden, "Akses dilarang: Peran tidak memiliki izin untuk tindakan ini")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// GetUser extracts authenticated JwtClaims from context, or returns nil.
func GetUser(ctx context.Context) *pkg.JwtClaims {
	val, _ := ctx.Value(userContextKey).(*pkg.JwtClaims)
	return val
}
