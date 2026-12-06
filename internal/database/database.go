package database

import (
	"backend-test/internal/config"
	"backend-test/internal/model"
	"fmt"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect opens PostgreSQL (when DATABASE_URL is set) or SQLite (fallback when CGO is enabled),
// configures high-performance GORM options, and runs AutoMigrate for all 12 CBT tables.
func Connect(cfg config.Config) (*gorm.DB, error) {
	dialector, isPostgres, err := openDialector(cfg)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		PrepareStmt:            !strings.Contains(cfg.DatabaseURL, "-pooler"),
		SkipDefaultTransaction: true,
		Logger:                 logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get underlying sql.DB: %w", err)
	}

	if isPostgres {
		if os.Getenv("VERCEL") != "" {
			sqlDB.SetMaxOpenConns(5)
			sqlDB.SetMaxIdleConns(2)
			sqlDB.SetConnMaxLifetime(5 * time.Minute)
		} else {
			sqlDB.SetMaxOpenConns(25)
			sqlDB.SetMaxIdleConns(10)
			sqlDB.SetConnMaxLifetime(30 * time.Minute)
		}
	} else {
		sqlDB.SetMaxOpenConns(1)
	}

	if cfg.AutoMigrate {
		if err := AutoMigrate(db); err != nil {
			return nil, err
		}
	}

	return db, nil
}

// AutoMigrate migrates all 12 CBT models in dependency order.
func AutoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.User{},
		&model.Kelas{},
		&model.SiswaProfile{},
		&model.GuruProfile{},
		&model.MataPelajaran{},
		&model.BankSoal{},
		&model.BankSoalFile{},
		&model.Soal{},
		&model.PilihanJawaban{},
		&model.Ujian{},
		&model.UjianKelas{},
		&model.SesiUjian{},
		&model.JawabanSiswa{},
	)
	if err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	return nil
}
