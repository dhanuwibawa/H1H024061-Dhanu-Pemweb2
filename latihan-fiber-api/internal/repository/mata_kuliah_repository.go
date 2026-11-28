package repository

import (
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

// Mengambil seluruh data mata kuliah.
func DaftarMataKuliah() ([]model.MataKuliah, error) {
	var daftar []model.MataKuliah

	err := config.DB.
		Order("semester ASC").
		Order("kode ASC").
		Find(&daftar).Error

	return daftar, err
}

// Mengambil mata kuliah berdasarkan ID.
func AmbilMataKuliahPerId(id uint) (model.MataKuliah, error) {
	var mataKuliah model.MataKuliah

	err := config.DB.First(&mataKuliah, id).Error

	return mataKuliah, err
}

// Menambahkan mata kuliah.
func SimpanMataKuliah(mataKuliah *model.MataKuliah) error {
	return config.DB.Create(mataKuliah).Error
}

// Memperbarui mata kuliah.
func PerbaruiMataKuliah(mataKuliah *model.MataKuliah) error {
	return config.DB.Model(mataKuliah).
		Select("Kode", "Nama", "SKS", "Semester").
		Updates(mataKuliah).Error
}

// Menghapus mata kuliah.
func HapusMataKuliah(mataKuliah *model.MataKuliah) error {
	return config.DB.Delete(mataKuliah).Error
}
