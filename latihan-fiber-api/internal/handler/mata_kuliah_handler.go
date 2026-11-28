package handler

import (
	"errors"
	"strconv"
	"strings"

	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/service"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

var mataKuliahService = service.BaruMataKuliahService()

// GET /api/mata-kuliah
func DaftarMataKuliah(c fiber.Ctx) error {
	daftar, err := mataKuliahService.Daftar()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal mengambil data mata kuliah",
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Data mata kuliah berhasil diambil",
		"data":  daftar,
	})
}

// GET /api/mata-kuliah/:id
func DetailMataKuliah(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "ID mata kuliah tidak valid",
		})
	}

	mataKuliah, err := mataKuliahService.AmbilPerId(uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"pesan": "Mata kuliah tidak ditemukan",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal mengambil detail mata kuliah",
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Detail mata kuliah berhasil diambil",
		"data":  mataKuliah,
	})
}

// POST /api/mata-kuliah
func TambahMataKuliah(c fiber.Ctx) error {
	var permintaan PermintaanMataKuliah

	if err := c.Bind().Body(&permintaan); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "Format JSON tidak valid",
		})
	}

	mataKuliah, err := ubahPermintaanKeMataKuliah(permintaan)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": err.Error(),
		})
	}

	if err := mataKuliahService.Simpan(&mataKuliah); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "Gagal menambahkan mata kuliah",
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"pesan": "Mata kuliah berhasil ditambahkan",
		"data":  mataKuliah,
	})
}

// PUT /api/mata-kuliah/:id
func UbahMataKuliah(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "ID mata kuliah tidak valid",
		})
	}

	mataKuliah, err := mataKuliahService.AmbilPerId(uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"pesan": "Mata kuliah tidak ditemukan",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal mengambil data mata kuliah",
		})
	}

	var permintaan PermintaanMataKuliah
	if err := c.Bind().Body(&permintaan); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "Format JSON tidak valid",
		})
	}

	mataKuliahBaru, err := ubahPermintaanKeMataKuliah(permintaan)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": err.Error(),
		})
	}

	mataKuliah.Kode = mataKuliahBaru.Kode
	mataKuliah.Nama = mataKuliahBaru.Nama
	mataKuliah.SKS = mataKuliahBaru.SKS
	mataKuliah.Semester = mataKuliahBaru.Semester

	if err := mataKuliahService.Perbarui(&mataKuliah); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "Gagal memperbarui mata kuliah",
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Mata kuliah berhasil diperbarui",
		"data":  mataKuliah,
	})
}

// DELETE /api/mata-kuliah/:id
func HapusMataKuliah(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"pesan": "ID mata kuliah tidak valid",
		})
	}

	mataKuliah, err := mataKuliahService.AmbilPerId(uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"pesan": "Mata kuliah tidak ditemukan",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal mengambil data mata kuliah",
		})
	}

	if err := mataKuliahService.Hapus(&mataKuliah); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal menghapus mata kuliah",
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Mata kuliah berhasil dihapus",
	})
}

// Mengubah DTO menjadi model Mata Kuliah.
func ubahPermintaanKeMataKuliah(p PermintaanMataKuliah) (model.MataKuliah, error) {
	p.Kode = strings.TrimSpace(p.Kode)
	p.Nama = strings.TrimSpace(p.Nama)

	if p.Kode == "" || p.Nama == "" || p.SKS <= 0 || p.Semester <= 0 {
		return model.MataKuliah{}, errors.New(
			"kode, nama, SKS, dan semester wajib diisi dengan nilai yang valid",
		)
	}

	return model.MataKuliah{
		Kode:     p.Kode,
		Nama:     p.Nama,
		SKS:      p.SKS,
		Semester: p.Semester,
	}, nil
}
