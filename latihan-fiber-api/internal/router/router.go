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

	// Endpoint Mahasiswa.
	mahasiswa := api.Group("/mahasiswa", middleware.KunciApi(apiKey))

	mahasiswa.Get("/", handler.DaftarMahasiswa)
	mahasiswa.Get("/:id", handler.DetailMahasiswa)
	mahasiswa.Post("/", handler.TambahMahasiswa)
	mahasiswa.Put("/:id", handler.UbahMahasiswa)
	mahasiswa.Delete("/:id", handler.HapusMahasiswa)
	mahasiswa.Patch("/:id/pulihkan", handler.PulihkanMahasiswa)

	// Endpoint Mata Kuliah.
	mataKuliah := api.Group("/mata-kuliah", middleware.KunciApi(apiKey))

	mataKuliah.Get("/", handler.DaftarMataKuliah)
	mataKuliah.Get("/:id", handler.DetailMataKuliah)
	mataKuliah.Post("/", handler.TambahMataKuliah)
	mataKuliah.Put("/:id", handler.UbahMataKuliah)
	mataKuliah.Delete("/:id", handler.HapusMataKuliah)

	// Endpoint Program Studi.
	programStudi := api.Group("/program-studi", middleware.KunciApi(apiKey))

	programStudi.Get("/", handler.DaftarProgramStudi)
}
