package model

import (
	"backend-test/internal/pkg"
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin Role = "ADMIN"
	RoleGuru  Role = "GURU"
	RoleSiswa Role = "SISWA"
)

type JenisKelamin string

const (
	JenisKelaminLakiLaki  JenisKelamin = "LAKI_LAKI"
	JenisKelaminPerempuan JenisKelamin = "PEREMPUAN"
)

// User maps to the `users` table.
type User struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	Username  string    `gorm:"uniqueIndex;size:100;not null" json:"username"`
	Nama      string    `gorm:"size:150;not null" json:"nama"`
	Email     *string   `gorm:"uniqueIndex;size:150" json:"email,omitempty"`
	Password  string    `gorm:"not null" json:"-"`
	Role      Role      `gorm:"size:20;not null;default:SISWA" json:"role"`
	IsActive  bool      `gorm:"not null;default:true" json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	SiswaProfile   *SiswaProfile `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"siswaProfile,omitempty"`
	GuruProfile    *GuruProfile  `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"guruProfile,omitempty"`
	BankSoalDibuat []BankSoal    `gorm:"foreignKey:PembuatID;constraint:OnDelete:RESTRICT" json:"bankSoalDibuat,omitempty"`
	SesiUjian      []SesiUjian   `gorm:"foreignKey:SiswaID;constraint:OnDelete:CASCADE" json:"sesiUjian,omitempty"`
}

func (User) TableName() string { return "users" }

func (u *User) BeforeCreate(_ *gorm.DB) error {
	if u.ID == "" {
		u.ID = pkg.NewID()
	}
	return nil
}

// Kelas maps to the `kelas` table.
type Kelas struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	Nama      string    `gorm:"uniqueIndex;size:100;not null" json:"nama"`
	Tingkat   int       `gorm:"not null" json:"tingkat"`
	Jurusan   *string   `gorm:"size:100" json:"jurusan,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Siswa      []SiswaProfile `gorm:"foreignKey:KelasID;constraint:OnDelete:RESTRICT" json:"siswa,omitempty"`
	UjianKelas []UjianKelas   `gorm:"foreignKey:KelasID;constraint:OnDelete:CASCADE" json:"ujianKelas,omitempty"`
}

func (Kelas) TableName() string { return "kelas" }

func (k *Kelas) BeforeCreate(_ *gorm.DB) error {
	if k.ID == "" {
		k.ID = pkg.NewID()
	}
	return nil
}

// SiswaProfile maps to the `siswa_profiles` table.
type SiswaProfile struct {
	ID           string        `gorm:"primaryKey;size:36" json:"id"`
	UserID       string        `gorm:"uniqueIndex;size:36;not null" json:"userId"`
	NISN         *string       `gorm:"uniqueIndex;size:50" json:"nisn,omitempty"`
	JenisKelamin *JenisKelamin `gorm:"size:20" json:"jenisKelamin,omitempty"`
	KelasID      string        `gorm:"index;size:36;not null" json:"kelasId"`
	CreatedAt    time.Time     `json:"createdAt"`
	UpdatedAt    time.Time     `json:"updatedAt"`

	User  *User  `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Kelas *Kelas `gorm:"foreignKey:KelasID;references:ID" json:"kelas,omitempty"`
}

func (SiswaProfile) TableName() string { return "siswa_profiles" }

func (s *SiswaProfile) BeforeCreate(_ *gorm.DB) error {
	if s.ID == "" {
		s.ID = pkg.NewID()
	}
	return nil
}

// GuruProfile maps to the `guru_profiles` table.
type GuruProfile struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	UserID    string    `gorm:"uniqueIndex;size:36;not null" json:"userId"`
	NIP       *string   `gorm:"uniqueIndex;size:50" json:"nip,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	User *User `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}

func (GuruProfile) TableName() string { return "guru_profiles" }

func (g *GuruProfile) BeforeCreate(_ *gorm.DB) error {
	if g.ID == "" {
		g.ID = pkg.NewID()
	}
	return nil
}
