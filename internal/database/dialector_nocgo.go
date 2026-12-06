//go:build !cgo

package database

import (
	"backend-test/internal/config"
	"errors"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openDialector(cfg config.Config) (gorm.Dialector, bool, error) {
	if cfg.DatabaseURL == "" {
		return nil, false, errors.New("DATABASE_URL is required when built without CGO (e.g. Vercel serverless)")
	}
	return postgres.New(postgres.Config{
		DSN:                  cfg.DatabaseURL,
		PreferSimpleProtocol: strings.Contains(cfg.DatabaseURL, "-pooler"),
	}), true, nil
}
