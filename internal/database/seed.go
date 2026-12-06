package database

import (
	"backend-test/internal/model"
	"backend-test/internal/pkg"
	"log"
	"time"

	"gorm.io/gorm"
)

// SeedIfEmpty populates initial classes, admin/guru accounts, subject, question bank,
// and an active exam if no users exist yet.
func SeedIfEmpty(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	return db.Transaction(func(tx *gorm.DB) error {
		jurusan := "MIPA"
		kelas1 := model.Kelas{Nama: "XII MIPA 1", Tingkat: 12, Jurusan: &jurusan}
		kelas2 := model.Kelas{Nama: "XII MIPA 2", Tingkat: 12, Jurusan: &jurusan}
		if err := tx.Create(&kelas1).Error; err != nil {
			return err
		}
		if err := tx.Create(&kelas2).Error; err != nil {
			return err
		}

		adminHash, _ := pkg.HashPassword("admin123")
		guruHash, _ := pkg.HashPassword("guru123")
		siswaHash, _ := pkg.HashPassword("siswa123")

		adminEmail := "admin@sekolah.sch.id"
		guruEmail := "guru@sekolah.sch.id"

		admin := model.User{
			Username: "admin",
			Nama:     "Administrator Sekolah",
			Email:    &adminEmail,
			Password: adminHash,
			Role:     model.RoleAdmin,
			IsActive: true,
		}
		if err := tx.Create(&admin).Error; err != nil {
			return err
		}

		nip := "198501012010011002"
		guru := model.User{
			Username: "guru",
			Nama:     "Guru Pendidikan Pancasila",
			Email:    &guruEmail,
			Password: guruHash,
			Role:     model.RoleGuru,
			IsActive: true,
			GuruProfile: &model.GuruProfile{
				NIP: &nip,
			},
		}
		if err := tx.Create(&guru).Error; err != nil {
			return err
		}

		nisn := "0081234567"
		jk := model.JenisKelaminLakiLaki
		siswa := model.User{
			Username: "siswa1",
			Nama:     "Budi Santoso",
			Password: siswaHash,
			Role:     model.RoleSiswa,
			IsActive: true,
			SiswaProfile: &model.SiswaProfile{
				NISN:         &nisn,
				JenisKelamin: &jk,
				KelasID:      kelas1.ID,
			},
		}
		if err := tx.Create(&siswa).Error; err != nil {
			return err
		}

		mapel := model.MataPelajaran{
			Kode: "PAN-XII",
			Nama: "Pendidikan Pancasila XII",
		}
		if err := tx.Create(&mapel).Error; err != nil {
			return err
		}

		descBank := "Paket soal ideologi negara, konstitusi, dan hak asasi manusia"
		bank := model.BankSoal{
			Kode:      "BS-PAN-01",
			Judul:     "Bank Soal Pendidikan Pancasila XII — PAS Semester Ganjil",
			Deskripsi: &descBank,
			MapelID:   mapel.ID,
			PembuatID: guru.ID,
		}
		if err := tx.Create(&bank).Error; err != nil {
			return err
		}

		soal1 := model.Soal{
			BankSoalID: bank.ID,
			NomorUrut:  1,
			TipeSoal:   model.TipeSoalPilihanGanda,
			Pertanyaan: "Dasar negara Republik Indonesia adalah?",
			BobotNilai: 1,
			PilihanJawaban: []model.PilihanJawaban{
				{Label: "A", Teks: "Pancasila", IsKunci: true},
				{Label: "B", Teks: "Piagam Jakarta", IsKunci: false},
				{Label: "C", Teks: "Tap MPR", IsKunci: false},
				{Label: "D", Teks: "Peraturan Pemerintah", IsKunci: false},
			},
		}
		if err := tx.Create(&soal1).Error; err != nil {
			return err
		}

		now := time.Now()
		token := "PAN-2026"
		descUjian := "Ujian Akhir Semester Pendidikan Pancasila Kurikulum Merdeka"
		ujian := model.Ujian{
			Judul:           "Penilaian Akhir Semester (PAS) — Pendidikan Pancasila XII",
			Deskripsi:       &descUjian,
			MapelID:         mapel.ID,
			BankSoalID:      bank.ID,
			Token:           &token,
			TokenUpdatedAt:  now,
			AutoRotateToken: false,
			DurasiMenit:     90,
			WaktuMulai:      now,
			WaktuSelesai:    now.Add(7 * 24 * time.Hour),
			AcakSoal:        true,
			AcakOpsi:        true,
			TampilkanNilai:  true,
			KKM:             75,
			Status:          model.StatusUjianAktif,
			TargetKelas: []model.UjianKelas{
				{KelasID: kelas1.ID},
				{KelasID: kelas2.ID},
			},
		}
		if err := tx.Create(&ujian).Error; err != nil {
			return err
		}

		log.Println("seed completed: admin/admin123, guru/guru123, siswa1/siswa123, token PAN-2026")
		return nil
	})
}
