package handler

import (
	"latihan-fiber-api/internal/service"

	"github.com/gofiber/fiber/v3"
)

var programStudiService = service.BaruProgramStudiService()

// GET /api/program-studi
func DaftarProgramStudi(c fiber.Ctx) error {
	daftar, err := programStudiService.Daftar()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"pesan": "Gagal mengambil data program studi",
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"pesan": "Data program studi berhasil diambil",
		"data":  daftar,
	})
}
