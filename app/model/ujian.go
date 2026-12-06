package model

import (
	"backend-test/app/pkg"
	"time"

	"gorm.io/gorm"
)

type StatusUjian string

const (
	StatusUjianDraft   StatusUjian = "DRAFT"
	StatusUjianAktif   StatusUjian = "AKTIF"
	StatusUjianSelesai StatusUjian = "SELESAI"
)

type StatusSesi string

const (
	StatusSesiBelumMulai        StatusSesi = "BELUM_MULAI"
	StatusSesiSedangMengerjakan StatusSesi = "SEDANG_MENGERJAKAN"
	StatusSesiSelesai           StatusSesi = "SELESAI"
	StatusSesiTerkunci          StatusSesi = "TERKUNCI"
)

// Ujian maps to the `ujian` table.
type Ujian struct {
	ID               string      `gorm:"primaryKey;size:36" json:"id"`
	Judul            string      `gorm:"size:255;not null" json:"judul"`
	Deskripsi        *string     `json:"deskripsi,omitempty"`
	MapelID          string      `gorm:"index;size:36;not null" json:"mapelId"`
	BankSoalID       string      `gorm:"index;size:36;not null" json:"bankSoalId"`
	Token            *string     `gorm:"size:30" json:"token,omitempty"`
	TokenUpdatedAt   time.Time   `gorm:"not null" json:"tokenUpdatedAt"`
	AutoRotateToken  bool        `gorm:"not null;default:true" json:"autoRotateToken"`
	DurasiMenit      int         `gorm:"not null;default:60" json:"durasiMenit"`
	WaktuMulai       time.Time   `gorm:"not null" json:"waktuMulai"`
	WaktuSelesai     time.Time   `gorm:"not null" json:"waktuSelesai"`
	AcakSoal         bool        `gorm:"not null;default:false" json:"acakSoal"`
	AcakOpsi         bool        `gorm:"not null;default:false" json:"acakOpsi"`
	TampilkanNilai   bool        `gorm:"not null;default:false" json:"tampilkanNilai"`
	KKM              float64     `gorm:"not null;default:75.0" json:"kkm"`
	BatasPelanggaran int         `gorm:"not null;default:3" json:"batasPelanggaran"`
	Status           StatusUjian `gorm:"size:20;not null;default:DRAFT;index" json:"status"`
	CreatedAt        time.Time   `json:"createdAt"`
	UpdatedAt        time.Time   `json:"updatedAt"`

	Mapel         *MataPelajaran `gorm:"foreignKey:MapelID;references:ID" json:"mapel,omitempty"`
	BankSoal      *BankSoal      `gorm:"foreignKey:BankSoalID;references:ID" json:"bankSoal,omitempty"`
	TargetKelas   []UjianKelas   `gorm:"foreignKey:UjianID;constraint:OnDelete:CASCADE" json:"targetKelas,omitempty"`
	SesiUjianList []SesiUjian    `gorm:"foreignKey:UjianID;constraint:OnDelete:CASCADE" json:"sesiUjianList,omitempty"`
}

func (Ujian) TableName() string { return "ujian" }

func (u *Ujian) BeforeCreate(_ *gorm.DB) error {
	if u.ID == "" {
		u.ID = pkg.NewID()
	}
	if u.TokenUpdatedAt.IsZero() {
		u.TokenUpdatedAt = time.Now()
	}
	return nil
}

// UjianKelas maps to the `ujian_kelas` pivot table.
type UjianKelas struct {
	ID      string `gorm:"primaryKey;size:36" json:"id"`
	UjianID string `gorm:"uniqueIndex:idx_ujian_kelas;size:36;not null" json:"ujianId"`
	KelasID string `gorm:"uniqueIndex:idx_ujian_kelas;size:36;not null" json:"kelasId"`

	Ujian *Ujian `gorm:"foreignKey:UjianID;references:ID" json:"ujian,omitempty"`
	Kelas *Kelas `gorm:"foreignKey:KelasID;references:ID" json:"kelas,omitempty"`
}

func (UjianKelas) TableName() string { return "ujian_kelas" }

func (uk *UjianKelas) BeforeCreate(_ *gorm.DB) error {
	if uk.ID == "" {
		uk.ID = pkg.NewID()
	}
	return nil
}

// SesiUjian maps to the `sesi_ujian` table.
type SesiUjian struct {
	ID                string     `gorm:"primaryKey;size:36" json:"id"`
	UjianID           string     `gorm:"uniqueIndex:idx_sesi_ujian_siswa;index:idx_sesi_ujian_status;size:36;not null" json:"ujianId"`
	SiswaID           string     `gorm:"uniqueIndex:idx_sesi_ujian_siswa;size:36;not null" json:"siswaId"`
	Status            StatusSesi `gorm:"size:30;not null;default:BELUM_MULAI;index;index:idx_sesi_ujian_status" json:"status"`
	WaktuMulai        *time.Time `json:"waktuMulai,omitempty"`
	WaktuSelesai      *time.Time `json:"waktuSelesai,omitempty"`
	SisaWaktuDetik    *int       `json:"sisaWaktuDetik,omitempty"`
	NilaiAkhir        *float64   `json:"nilaiAkhir,omitempty"`
	JumlahPelanggaran int        `gorm:"not null;default:0" json:"jumlahPelanggaran"`
	IPAddress         *string    `gorm:"size:64" json:"ipAddress,omitempty"`
	UserAgent         *string    `json:"userAgent,omitempty"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`

	Ujian       *Ujian         `gorm:"foreignKey:UjianID;references:ID" json:"ujian,omitempty"`
	Siswa       *User          `gorm:"foreignKey:SiswaID;references:ID" json:"siswa,omitempty"`
	JawabanList []JawabanSiswa `gorm:"foreignKey:SesiUjianID;constraint:OnDelete:CASCADE" json:"jawabanList,omitempty"`
}

func (SesiUjian) TableName() string { return "sesi_ujian" }

func (s *SesiUjian) BeforeCreate(_ *gorm.DB) error {
	if s.ID == "" {
		s.ID = pkg.NewID()
	}
	return nil
}

// JawabanSiswa maps to the `jawaban_siswa` table.
type JawabanSiswa struct {
	ID           string    `gorm:"primaryKey;size:36" json:"id"`
	SesiUjianID  string    `gorm:"uniqueIndex:idx_jawaban_sesi_soal;index:idx_jawaban_sesi;size:36;not null" json:"sesiUjianId"`
	SoalID       string    `gorm:"uniqueIndex:idx_jawaban_sesi_soal;size:36;not null" json:"soalId"`
	PilihanID    *string   `gorm:"index;size:36" json:"pilihanId,omitempty"`
	JawabanEssay *string   `gorm:"type:text" json:"jawabanEssay,omitempty"`
	IsRaguRagu   bool      `gorm:"not null;default:false" json:"isRaguRagu"`
	IsBenar      *bool     `json:"isBenar,omitempty"`
	Skor         *float64  `json:"skor,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`

	SesiUjian *SesiUjian      `gorm:"foreignKey:SesiUjianID;references:ID" json:"sesiUjian,omitempty"`
	Soal      *Soal           `gorm:"foreignKey:SoalID;references:ID" json:"soal,omitempty"`
	Pilihan   *PilihanJawaban `gorm:"foreignKey:PilihanID;references:ID;constraint:OnDelete:SET NULL" json:"pilihan,omitempty"`
}

func (JawabanSiswa) TableName() string { return "jawaban_siswa" }

func (j *JawabanSiswa) BeforeCreate(_ *gorm.DB) error {
	if j.ID == "" {
		j.ID = pkg.NewID()
	}
	return nil
}
