package service

import (
	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/repository"
)

type MahasiswaService struct{}

func BaruMahasiswaService() *MahasiswaService {
	return &MahasiswaService{}
}

// Mengambil daftar mahasiswa.
func (s *MahasiswaService) Ambil(filter repository.FilterMahasiswa) ([]model.Mahasiswa, int64, error) {
	return repository.Ambil(filter)
}

// Mengambil detail mahasiswa.
func (s *MahasiswaService) AmbilPerId(id uint) (model.Mahasiswa, error) {
	return repository.AmbilPerId(id)
}

// Menambahkan mahasiswa.
func (s *MahasiswaService) Simpan(mahasiswa *model.Mahasiswa) error {
	return repository.Simpan(mahasiswa)
}

// Memperbarui mahasiswa.
func (s *MahasiswaService) Perbarui(mahasiswa *model.Mahasiswa) error {
	return repository.Perbarui(mahasiswa)
}

// Menghapus mahasiswa.
func (s *MahasiswaService) Hapus(mahasiswa *model.Mahasiswa) error {
	return repository.Hapus(mahasiswa)
}

func (s *MahasiswaService) Pulihkan(id uint) error {
	return repository.Pulihkan(id)
}
