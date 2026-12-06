package model

import (
	"backend-test/internal/pkg"
	"time"

	"gorm.io/gorm"
)

type TipeSoal string

const (
	TipeSoalPilihanGanda TipeSoal = "PILIHAN_GANDA"
	TipeSoalEssay        TipeSoal = "ESSAY"
	TipeSoalBenarSalah   TipeSoal = "BENAR_SALAH"
)

// MataPelajaran maps to the `mata_pelajaran` table.
type MataPelajaran struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	Kode      string    `gorm:"uniqueIndex;size:50;not null" json:"kode"`
	Nama      string    `gorm:"size:150;not null" json:"nama"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	BankSoal []BankSoal `gorm:"foreignKey:MapelID;constraint:OnDelete:RESTRICT" json:"bankSoal,omitempty"`
	Ujian    []Ujian    `gorm:"foreignKey:MapelID;constraint:OnDelete:RESTRICT" json:"ujian,omitempty"`
}

func (MataPelajaran) TableName() string { return "mata_pelajaran" }

func (m *MataPelajaran) BeforeCreate(_ *gorm.DB) error {
	if m.ID == "" {
		m.ID = pkg.NewID()
	}
	return nil
}

// BankSoal maps to the `bank_soal` table.
type BankSoal struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	Kode      string    `gorm:"uniqueIndex;size:50;not null" json:"kode"`
	Judul     string    `gorm:"size:255;not null" json:"judul"`
	Deskripsi *string   `json:"deskripsi,omitempty"`
	MapelID   string    `gorm:"index;size:36;not null" json:"mapelId"`
	PembuatID string    `gorm:"index;size:36;not null" json:"pembuatId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Mapel     *MataPelajaran `gorm:"foreignKey:MapelID;references:ID" json:"mapel,omitempty"`
	Pembuat   *User          `gorm:"foreignKey:PembuatID;references:ID" json:"pembuat,omitempty"`
	SoalList  []Soal         `gorm:"foreignKey:BankSoalID;constraint:OnDelete:CASCADE" json:"soalList,omitempty"`
	UjianList []Ujian        `gorm:"foreignKey:BankSoalID;constraint:OnDelete:RESTRICT" json:"ujianList,omitempty"`
	Softfiles []BankSoalFile `gorm:"foreignKey:BankSoalID;constraint:OnDelete:CASCADE" json:"softfiles,omitempty"`
}

func (BankSoal) TableName() string { return "bank_soal" }

func (b *BankSoal) BeforeCreate(_ *gorm.DB) error {
	if b.ID == "" {
		b.ID = pkg.NewID()
	}
	return nil
}

// BankSoalFile maps to the `bank_soal_files` table.
type BankSoalFile struct {
	ID           string    `gorm:"primaryKey;size:36" json:"id"`
	BankSoalID   string    `gorm:"index;size:36;not null" json:"bankSoalId"`
	NamaFile     string    `gorm:"size:255;not null" json:"namaFile"`
	Format       string    `gorm:"size:20;not null" json:"format"`
	MimeType     string    `gorm:"size:100;not null" json:"mimeType"`
	UkuranByte   int       `gorm:"not null;default:0" json:"ukuranByte"`
	CloudinaryID string    `gorm:"size:255;not null" json:"cloudinaryId"`
	FileURL      string    `gorm:"not null" json:"fileUrl"`
	UploadedByID *string   `gorm:"size:36" json:"uploadedById,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (BankSoalFile) TableName() string { return "bank_soal_files" }

func (f *BankSoalFile) BeforeCreate(_ *gorm.DB) error {
	if f.ID == "" {
		f.ID = pkg.NewID()
	}
	return nil
}

// Soal maps to the `soal` table.
type Soal struct {
	ID         string    `gorm:"primaryKey;size:36" json:"id"`
	BankSoalID string    `gorm:"index;size:36;not null" json:"bankSoalId"`
	NomorUrut  int       `gorm:"not null;default:1" json:"nomorUrut"`
	TipeSoal   TipeSoal  `gorm:"size:30;not null;default:PILIHAN_GANDA" json:"tipeSoal"`
	Pertanyaan string    `gorm:"type:text;not null" json:"pertanyaan"`
	GambarURL  *string   `json:"gambarUrl,omitempty"`
	AudioURL   *string   `json:"audioUrl,omitempty"`
	BobotNilai float64   `gorm:"not null;default:1.0" json:"bobotNilai"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`

	PilihanJawaban []PilihanJawaban `gorm:"foreignKey:SoalID;constraint:OnDelete:CASCADE" json:"pilihanJawaban,omitempty"`
	JawabanSiswa   []JawabanSiswa   `gorm:"foreignKey:SoalID;constraint:OnDelete:CASCADE" json:"jawabanSiswa,omitempty"`
}

func (Soal) TableName() string { return "soal" }

func (s *Soal) BeforeCreate(_ *gorm.DB) error {
	if s.ID == "" {
		s.ID = pkg.NewID()
	}
	return nil
}

// PilihanJawaban maps to the `pilihan_jawaban` table.
type PilihanJawaban struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	SoalID    string    `gorm:"index;size:36;not null" json:"soalId"`
	Label     string    `gorm:"size:10;not null" json:"label"`
	Teks      string    `gorm:"type:text;not null" json:"teks"`
	GambarURL *string   `json:"gambarUrl,omitempty"`
	IsKunci   bool      `gorm:"not null;default:false" json:"isKunci"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (PilihanJawaban) TableName() string { return "pilihan_jawaban" }

func (p *PilihanJawaban) BeforeCreate(_ *gorm.DB) error {
	if p.ID == "" {
		p.ID = pkg.NewID()
	}
	return nil
}
