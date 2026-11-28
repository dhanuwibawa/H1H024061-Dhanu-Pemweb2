package repository

import (
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"

	"gorm.io/gorm"
)

type FilterMahasiswa struct {
	Cari       string
	Angkatan   int
	Halaman    int
	PerHalaman int
}

// Mengambil daftar mahasiswa dengan pencarian dan pagination.
func Ambil(filter FilterMahasiswa) ([]model.Mahasiswa, int64, error) {
	var daftar []model.Mahasiswa
	var total int64

	kueri := config.DB.Model(&model.Mahasiswa{})

	if filter.Cari != "" {
		pola := "%" + filter.Cari + "%"
		kueri = kueri.Where(
			"nama LIKE ? OR nim LIKE ?",
			pola,
			pola,
		)
	}

	if filter.Angkatan > 0 {
		kueri = kueri.Where("angkatan = ?", filter.Angkatan)
	}

	if err := kueri.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Halaman < 1 {
		filter.Halaman = 1
	}

	if filter.PerHalaman < 1 {
		filter.PerHalaman = 10
	}

	lompat := (filter.Halaman - 1) * filter.PerHalaman

	err := kueri.
		Preload("ProgramStudi").
		Order("nama ASC").
		Limit(filter.PerHalaman).
		Offset(lompat).
		Find(&daftar).Error

	if err != nil {
		return nil, 0, err
	}

	return daftar, total, nil
}

// Mengambil satu mahasiswa berdasarkan ID.
func AmbilPerId(id uint) (model.Mahasiswa, error) {
	var mahasiswa model.Mahasiswa

	err := config.DB.
		Preload("ProgramStudi").
		First(&mahasiswa, id).Error

	return mahasiswa, err
}

// Menambahkan mahasiswa.
func Simpan(mahasiswa *model.Mahasiswa) error {
	return config.DB.Create(mahasiswa).Error
}

// Memperbarui data mahasiswa.
func Perbarui(mahasiswa *model.Mahasiswa) error {
	return config.DB.Save(mahasiswa).Error
}

// Menghapus mahasiswa menggunakan soft delete.
func Hapus(mahasiswa *model.Mahasiswa) error {
	return config.DB.Delete(mahasiswa).Error
}

func Pulihkan(id uint) error {
	var mahasiswa model.Mahasiswa

	// Cari data termasuk yang sudah di-soft-delete.
	err := config.DB.Unscoped().
		First(&mahasiswa, id).Error

	if err != nil {
		return err
	}

	// Pastikan data memang sedang terhapus.
	if !mahasiswa.DeletedAt.Valid {
		return gorm.ErrInvalidData
	}

	// Pulihkan data mahasiswa.
	return config.DB.Unscoped().
		Model(&mahasiswa).
		Update("deleted_at", nil).Error
}
