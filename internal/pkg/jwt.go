package pkg

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JwtClaims represents the authenticated user payload stored in JWTs.
type JwtClaims struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Nama     string `json:"nama"`
	Role     string `json:"role"`
	KelasID  string `json:"kelasId,omitempty"`
	jwt.RegisteredClaims
}

// SignToken creates a signed HS256 JWT valid for 24 hours.
func SignToken(secret string, claims JwtClaims) (string, error) {
	now := time.Now()
	claims.IssuedAt = jwt.NewNumericDate(now)
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(24 * time.Hour))

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// VerifyToken validates an HS256 JWT string and returns its claims.
func VerifyToken(secret, tokenStr string) (*JwtClaims, error) {
	parsed, err := jwt.ParseWithClaims(tokenStr, &JwtClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(secret), nil
	})
	if err != nil || !parsed.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := parsed.Claims.(*JwtClaims)
	if !ok {
		return nil, ErrInvalidToken
	}
	return claims, nil
}
