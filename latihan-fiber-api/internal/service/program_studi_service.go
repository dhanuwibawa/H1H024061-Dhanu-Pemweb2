package service

import "latihan-fiber-api/internal/repository"

type ProgramStudiService struct{}

func BaruProgramStudiService() *ProgramStudiService {
	return &ProgramStudiService{}
}

// Mengambil program studi beserta jumlah mahasiswa.
func (s *ProgramStudiService) Daftar() ([]repository.RingkasanProgramStudi, error) {
	return repository.DaftarProgramStudi()
}
