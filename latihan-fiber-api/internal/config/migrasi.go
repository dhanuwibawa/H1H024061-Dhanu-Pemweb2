package config

import (
	"log"

	"latihan-fiber-api/internal/model"
)

func Migrasi() {
	err := DB.AutoMigrate(
		&model.ProgramStudi{},
		&model.Mahasiswa{},
		&model.MataKuliah{},
		&model.Pengguna{},
		&model.TokenBlacklist{},
	)

	if err != nil {
		log.Fatal("Gagal melakukan migrasi database: ", err)
	}

	log.Println("Migrasi database berhasil")
}

func DataAwal() {
	var jumlah int64

	if err := DB.Model(&model.ProgramStudi{}).Count(&jumlah).Error; err != nil {
		log.Fatal("Gagal memeriksa data program studi: ", err)
	}

	if jumlah > 0 {
		log.Println("Data program studi sudah tersedia, seeding dilewati")
		return
	}

	programStudi := []model.ProgramStudi{
		{Kode: "TK", Nama: "Teknik Komputer", Jenjang: "S1"},
		{Kode: "IF", Nama: "Informatika", Jenjang: "S1"},
		{Kode: "TE", Nama: "Teknik Elektro", Jenjang: "S1"},
	}

	if err := DB.Create(&programStudi).Error; err != nil {
		log.Fatal("Gagal memasukkan data awal: ", err)
	}

	log.Println("Data awal program studi berhasil ditambahkan")
}
