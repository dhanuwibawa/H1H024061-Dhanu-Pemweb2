package handler

import (
	"strings"

	"latihan-fiber-api/internal/auth"
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"

	"github.com/gofiber/fiber/v3"
)

// Logout mencabut token JWT yang sedang digunakan.
func Logout(c fiber.Ctx) error {
	header := c.Get("Authorization")
	bagian := strings.SplitN(header, " ", 2)

	if len(bagian) != 2 || !strings.EqualFold(bagian[0], "Bearer") {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Token autentikasi diperlukan",
		})
	}

	tokenString := strings.TrimSpace(bagian[1])

	konf := config.Muat()
	klaim, err := auth.PeriksaToken(tokenString, konf.JwtSecret)

	if err != nil || klaim.ExpiresAt == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Token tidak valid atau sudah kedaluwarsa",
		})
	}

	tokenBlacklist := model.TokenBlacklist{
		TokenHash: auth.HashToken(tokenString),
		ExpiresAt: klaim.ExpiresAt.Time,
	}

	if err := config.DB.Create(&tokenBlacklist).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Gagal mencabut token",
		})
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Logout berhasil",
	})
}
