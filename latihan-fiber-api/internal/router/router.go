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

	// Endpoint autentikasi: tidak memerlukan JWT.
	authRoute := api.Group("/auth")
	authRoute.Post("/registrasi", handler.Registrasi)
	authRoute.Post("/login", handler.Login)

	// Endpoint yang memerlukan autentikasi JWT.
	terlindungi := api.Group("", middleware.Autentikasi())

	// Profil pengguna yang sedang login.
	terlindungi.Get("/auth/profil", handler.Profil)
	terlindungi.Post("/auth/logout", handler.Logout)

	// Memperbarui JWT menggunakan token lama yang masih berlaku.
	terlindungi.Post("/auth/segarkan", handler.Segarkan)

	// Endpoint Mahasiswa.
	mahasiswa := terlindungi.Group("/mahasiswa")

	// Semua pengguna yang sudah login dapat melihat data.
	mahasiswa.Get("/", handler.DaftarMahasiswa)
	mahasiswa.Get("/:id", handler.DetailMahasiswa)

	// Hanya admin yang dapat mengubah data mahasiswa.
	mahasiswa.Post("/", middleware.HanyaPeran("admin"), handler.TambahMahasiswa)
	mahasiswa.Put("/:id", middleware.HanyaPeran("admin"), handler.UbahMahasiswa)
	mahasiswa.Delete("/:id", middleware.HanyaPeran("admin"), handler.HapusMahasiswa)
	mahasiswa.Patch("/:id/pulihkan", middleware.HanyaPeran("admin"), handler.PulihkanMahasiswa)

	// Endpoint Mata Kuliah tetap menggunakan API Key.
	mataKuliah := api.Group("/mata-kuliah", middleware.KunciApi(apiKey))

	mataKuliah.Get("/", handler.DaftarMataKuliah)
	mataKuliah.Get("/:id", handler.DetailMataKuliah)
	mataKuliah.Post("/", handler.TambahMataKuliah)
	mataKuliah.Put("/:id", handler.UbahMataKuliah)
	mataKuliah.Delete("/:id", handler.HapusMataKuliah)

	// Endpoint Program Studi tetap menggunakan API Key.
	programStudi := api.Group("/program-studi", middleware.KunciApi(apiKey))

	programStudi.Get("/", handler.DaftarProgramStudi)
}
