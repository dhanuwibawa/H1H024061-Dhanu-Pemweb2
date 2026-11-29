package handler

import (
	"errors"
	"strconv"

	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/repository"
	"latihan-fiber-api/internal/service"
	"latihan-fiber-api/internal/validasi"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

var mahasiswaService = service.BaruMahasiswaService()

// GET /api/mahasiswa
func DaftarMahasiswa(c fiber.Ctx) error {
	halaman, _ := strconv.Atoi(c.Query("halaman", "1"))
	perHalaman, _ := strconv.Atoi(c.Query("per_halaman", "10"))
	angkatan, _ := strconv.Atoi(c.Query("angkatan", "0"))

	filter := repository.FilterMahasiswa{
		Cari:       c.Query("cari"),
		Angkatan:   angkatan,
		Halaman:    halaman,
		PerHalaman: perHalaman,
	}

	daftar, total, err := mahasiswaService.Ambil(filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal mengambil data mahasiswa",
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Data mahasiswa berhasil diambil",
		"data":  daftar,
		"pagination": fiber.Map{
			"halaman":       halaman,
			"per_halaman":   perHalaman,
			"total_data":    total,
			"total_halaman": (total + int64(perHalaman) - 1) / int64(perHalaman),
		},
	})
}

// GET /api/mahasiswa/:id
func DetailMahasiswa(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "ID mahasiswa tidak valid",
		})
	}

	mahasiswa, err := mahasiswaService.AmbilPerId(uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"pesan": "Mahasiswa tidak ditemukan",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal mengambil detail mahasiswa",
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Detail mahasiswa berhasil diambil",
		"data":  mahasiswa,
	})
}

// POST /api/mahasiswa
func TambahMahasiswa(c fiber.Ctx) error {
	var permintaan PermintaanMahasiswa

	if err := c.Bind().Body(&permintaan); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "Format JSON tidak valid",
		})
	}

	// Memeriksa validasi DTO
	galat := validasi.Periksa(permintaan)
	if galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Validasi gagal",
			"galat":  galat,
		})
	}

	mahasiswa, err := ubahPermintaanKeMahasiswa(permintaan)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": err.Error(),
		})
	}

	if err := mahasiswaService.Simpan(&mahasiswa); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "Gagal menambahkan mahasiswa",
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"pesan": "Mahasiswa berhasil ditambahkan",
		"data":  mahasiswa,
	})
}

// PUT /api/mahasiswa/:id
func UbahMahasiswa(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "ID mahasiswa tidak valid",
		})
	}

	mahasiswa, err := mahasiswaService.AmbilPerId(uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"pesan": "Mahasiswa tidak ditemukan",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal mengambil data mahasiswa",
		})
	}

	var permintaan PermintaanMahasiswa
	if err := c.Bind().Body(&permintaan); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "Format JSON tidak valid",
		})
	}

	// Memeriksa validasi DTO
	galat := validasi.Periksa(permintaan)
	if galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Validasi gagal",
			"galat":  galat,
		})
	}

	mahasiswaBaru, err := ubahPermintaanKeMahasiswa(permintaan)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": err.Error(),
		})
	}

	mahasiswa.ProgramStudiID = mahasiswaBaru.ProgramStudiID
	mahasiswa.Nim = mahasiswaBaru.Nim
	mahasiswa.Nama = mahasiswaBaru.Nama
	mahasiswa.Email = mahasiswaBaru.Email
	mahasiswa.Angkatan = mahasiswaBaru.Angkatan
	mahasiswa.Ipk = mahasiswaBaru.Ipk

	if permintaan.Aktif != nil {
		mahasiswa.Aktif = *permintaan.Aktif
	}

	if err := mahasiswaService.Perbarui(&mahasiswa); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "Gagal memperbarui mahasiswa",
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Mahasiswa berhasil diperbarui",
		"data":  mahasiswa,
	})
}

// DELETE /api/mahasiswa/:id
func HapusMahasiswa(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "ID mahasiswa tidak valid",
		})
	}

	mahasiswa, err := mahasiswaService.AmbilPerId(uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"pesan": "Mahasiswa tidak ditemukan",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal mengambil data mahasiswa",
		})
	}

	if err := mahasiswaService.Hapus(&mahasiswa); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal menghapus mahasiswa",
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Mahasiswa berhasil dihapus",
	})
}

// Mengubah DTO menjadi model Mahasiswa
func ubahPermintaanKeMahasiswa(p PermintaanMahasiswa) (model.Mahasiswa, error) {
	if p.ProgramStudiID == 0 ||
		p.Nim == "" ||
		p.Nama == "" ||
		p.Email == "" ||
		p.Angkatan <= 0 ||
		p.Ipk < 0 ||
		p.Ipk > 4 {
		return model.Mahasiswa{}, errors.New("data mahasiswa belum lengkap atau tidak valid")
	}

	aktif := true
	if p.Aktif != nil {
		aktif = *p.Aktif
	}

	return model.Mahasiswa{
		ProgramStudiID: p.ProgramStudiID,
		Nim:            p.Nim,
		Nama:           p.Nama,
		Email:          p.Email,
		Angkatan:       p.Angkatan,
		Ipk:            p.Ipk,
		Aktif:          aktif,
	}, nil
}

// PUT /api/mahasiswa/:id/pulihkan
func PulihkanMahasiswa(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "ID mahasiswa tidak valid",
		})
	}

	err = mahasiswaService.Pulihkan(uint(id))

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"pesan": "Mahasiswa tidak ditemukan",
		})
	}

	if errors.Is(err, gorm.ErrInvalidData) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "Mahasiswa tidak sedang dalam kondisi terhapus",
		})
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal memulihkan mahasiswa",
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Mahasiswa berhasil dipulihkan",
	})
}
