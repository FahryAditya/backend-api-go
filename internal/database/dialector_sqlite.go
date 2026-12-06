//go:build cgo

package database

import (
	"backend-test/internal/config"
	"fmt"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openDialector(cfg config.Config) (gorm.Dialector, bool, error) {
	if cfg.DatabaseURL != "" {
		return postgres.New(postgres.Config{
			DSN:                  cfg.DatabaseURL,
			PreferSimpleProtocol: strings.Contains(cfg.DatabaseURL, "-pooler"),
		}), true, nil
	}
	sep := "?"
	if strings.Contains(cfg.DBPath, "?") {
		sep = "&"
	}
	dsn := fmt.Sprintf("%s%s_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on", cfg.DBPath, sep)
	return sqlite.Open(dsn), false, nil
}
