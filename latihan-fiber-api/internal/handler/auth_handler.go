package handler

import (
	"errors"
	"strconv"

	"latihan-fiber-api/internal/auth"
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/validasi"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Registrasi membuat akun pengguna baru.
func Registrasi(c fiber.Ctx) error {
	var permintaan PermintaanRegistrasi

	// Membaca JSON dari request.
	if err := c.Bind().Body(&permintaan); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Format permintaan tidak valid",
		})
	}

	// Memeriksa validasi input.
	galat := validasi.Periksa(permintaan)
	if galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Validasi gagal",
			"galat":  galat,
		})
	}

	// Memeriksa apakah email sudah digunakan.
	var penggunaLama model.Pengguna

	err := config.DB.
		Where("email = ?", permintaan.Email).
		First(&penggunaLama).Error

	if err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Email sudah terdaftar",
		})
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Terjadi kesalahan pada server",
		})
	}

	// Mengubah kata sandi menjadi hash bcrypt.
	hashSandi, err := bcrypt.GenerateFromPassword(
		[]byte(permintaan.KataSandi),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Gagal memproses kata sandi",
		})
	}

	// Membuat data pengguna baru.
	pengguna := model.Pengguna{
		Nama:      permintaan.Nama,
		Email:     permintaan.Email,
		KataSandi: string(hashSandi),
		Peran:     "mahasiswa",
	}

	if err := config.DB.Create(&pengguna).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Gagal membuat akun pengguna",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Registrasi berhasil",
		"data": fiber.Map{
			"id":    pengguna.ID,
			"nama":  pengguna.Nama,
			"email": pengguna.Email,
			"peran": pengguna.Peran,
		},
	})
}

// Login memeriksa kredensial dan menerbitkan JWT.
func Login(c fiber.Ctx) error {
	var permintaan PermintaanLogin

	if err := c.Bind().Body(&permintaan); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Format permintaan tidak valid",
		})
	}

	galat := validasi.Periksa(permintaan)
	if galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Validasi gagal",
			"galat":  galat,
		})
	}

	// Mencari pengguna berdasarkan email.
	var pengguna model.Pengguna

	err := config.DB.
		Where("email = ?", permintaan.Email).
		First(&pengguna).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Email atau kata sandi salah",
		})
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Terjadi kesalahan pada server",
		})
	}

	// Membandingkan kata sandi dengan hash yang tersimpan.
	err = bcrypt.CompareHashAndPassword(
		[]byte(pengguna.KataSandi),
		[]byte(permintaan.KataSandi),
	)

	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Email atau kata sandi salah",
		})
	}

	// Menerbitkan JWT.
	token, err := auth.TerbitkanToken(
		pengguna.ID,
		pengguna.Peran,
		config.Muat().JwtSecret,
		config.Muat().JwtTtlMenit,
	)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Gagal menerbitkan token",
		})
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Login berhasil",
		"data": fiber.Map{
			"token": token,
			"pengguna": fiber.Map{
				"id":    pengguna.ID,
				"nama":  pengguna.Nama,
				"email": pengguna.Email,
				"peran": pengguna.Peran,
			},
		},
	})
}

// Profil menampilkan informasi pengguna yang sedang login.
func Profil(c fiber.Ctx) error {
	idPengguna := c.Locals("id_pengguna")

	var id uint

	switch nilai := idPengguna.(type) {
	case uint:
		id = nilai
	case int:
		if nilai > 0 {
			id = uint(nilai)
		}
	case string:
		angka, err := strconv.ParseUint(nilai, 10, 64)
		if err == nil {
			id = uint(angka)
		}
	}

	if id == 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Pengguna belum terautentikasi",
		})
	}

	var pengguna model.Pengguna

	if err := config.DB.First(&pengguna, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Pengguna tidak ditemukan",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Terjadi kesalahan pada server",
		})
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Profil pengguna berhasil ditemukan",
		"data": fiber.Map{
			"id":    pengguna.ID,
			"nama":  pengguna.Nama,
			"email": pengguna.Email,
			"peran": pengguna.Peran,
		},
	})
}

// Segarkan menerbitkan JWT baru berdasarkan token lama yang masih berlaku.
func Segarkan(c fiber.Ctx) error {
	// Mengambil ID pengguna dari middleware autentikasi.
	idPengguna, ok := c.Locals("id_pengguna").(uint)

	if !ok || idPengguna == 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Pengguna belum terautentikasi",
		})
	}

	// Memastikan pengguna masih terdaftar di database.
	var pengguna model.Pengguna

	if err := config.DB.First(&pengguna, idPengguna).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Pengguna tidak ditemukan",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Terjadi kesalahan pada server",
		})
	}

	// Membaca konfigurasi JWT.
	konf := config.Muat()

	// Menerbitkan token baru.
	tokenBaru, err := auth.TerbitkanToken(
		pengguna.ID,
		pengguna.Peran,
		konf.JwtSecret,
		konf.JwtTtlMenit,
	)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Gagal menerbitkan token baru",
		})
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Token berhasil diperbarui",
		"data": fiber.Map{
			"token": tokenBaru,
			"pengguna": fiber.Map{
				"id":    pengguna.ID,
				"nama":  pengguna.Nama,
				"email": pengguna.Email,
				"peran": pengguna.Peran,
			},
		},
	})
}
