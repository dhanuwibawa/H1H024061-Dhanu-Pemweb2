package service

import (
	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/repository"
)

type MataKuliahService struct{}

func BaruMataKuliahService() *MataKuliahService {
	return &MataKuliahService{}
}

// Mengambil seluruh mata kuliah.
func (s *MataKuliahService) Daftar() ([]model.MataKuliah, error) {
	return repository.DaftarMataKuliah()
}

// Mengambil detail mata kuliah.
func (s *MataKuliahService) AmbilPerId(id uint) (model.MataKuliah, error) {
	return repository.AmbilMataKuliahPerId(id)
}

// Menambahkan mata kuliah.
func (s *MataKuliahService) Simpan(mataKuliah *model.MataKuliah) error {
	return repository.SimpanMataKuliah(mataKuliah)
}

// Memperbarui mata kuliah.
func (s *MataKuliahService) Perbarui(mataKuliah *model.MataKuliah) error {
	return repository.PerbaruiMataKuliah(mataKuliah)
}

// Menghapus mata kuliah.
func (s *MataKuliahService) Hapus(mataKuliah *model.MataKuliah) error {
	return repository.HapusMataKuliah(mataKuliah)
}
