package router

import (
	"latihan-fiber-api/internal/handler"
	"latihan-fiber-api/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

func Daftarkan(app *fiber.App, apiKey string) {
	api := app.Group("/api")

	// Endpoint untuk mengecek status API.
	api.Get("/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"pesan": "API Pemweb2 Fiber berjalan",
		})
	})

	// Seluruh endpoint mahasiswa menggunakan middleware API Key.
	mahasiswa := api.Group("/mahasiswa", middleware.KunciApi(apiKey))

	mahasiswa.Get("/", handler.DaftarMahasiswa)
	mahasiswa.Get("/:id", handler.DetailMahasiswa)
	mahasiswa.Post("/", handler.TambahMahasiswa)
	mahasiswa.Put("/:id", handler.UbahMahasiswa)
	mahasiswa.Delete("/:id", handler.HapusMahasiswa)
	mahasiswa.Patch("/:id/pulihkan", handler.PulihkanMahasiswa)
}
