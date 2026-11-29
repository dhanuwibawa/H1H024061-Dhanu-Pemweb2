package middleware

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"latihan-fiber-api/internal/auth"
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// Autentikasi memeriksa JWT dan daftar hitam token.
func Autentikasi() fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")

		if header == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Token autentikasi diperlukan",
			})
		}

		bagian := strings.SplitN(header, " ", 2)

		if len(bagian) != 2 || !strings.EqualFold(bagian[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Format token tidak valid",
			})
		}

		tokenString := strings.TrimSpace(bagian[1])

		if tokenString == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Token autentikasi diperlukan",
			})
		}

		konf := config.Muat()

		klaim, err := auth.PeriksaToken(tokenString, konf.JwtSecret)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Token tidak valid atau sudah kedaluwarsa",
			})
		}

		// Memeriksa apakah token sudah dicabut.
		var tokenDicabut model.TokenBlacklist

		err = config.DB.Where(
			"token_hash = ? AND expires_at > ?",
			auth.HashToken(tokenString),
			time.Now(),
		).First(&tokenDicabut).Error

		if err == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Token sudah dicabut",
			})
		}

		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Terjadi kesalahan pada server",
			})
		}

		id, err := strconv.ParseUint(klaim.Subject, 10, 64)
		if err != nil || id == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Informasi pengguna pada token tidak valid",
			})
		}

		c.Locals("id_pengguna", uint(id))
		c.Locals("peran", klaim.Peran)

		return c.Next()
	}
}

// HanyaPeran membatasi akses berdasarkan peran pengguna.
func HanyaPeran(peranDiizinkan ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		peranPengguna, ok := c.Locals("peran").(string)

		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Akses ditolak",
			})
		}

		for _, peran := range peranDiizinkan {
			if peranPengguna == peran {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Anda tidak memiliki hak akses",
		})
	}
}
