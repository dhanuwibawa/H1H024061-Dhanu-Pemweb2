package main

import (
	"errors"
	"log"

	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/middleware"
	"latihan-fiber-api/internal/router"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func main() {
	// Membaca konfigurasi dari file .env.
	konf := config.Muat()

	// Menghubungkan aplikasi ke database MySQL.
	config.HubungkanBasisData(konf)

	// Membuat atau menyesuaikan struktur tabel.
	config.Migrasi()

	// Memasukkan data awal jika program studi masih kosong.
	config.DataAwal()

	// Membuat aplikasi Fiber.
	app := fiber.New(fiber.Config{
		AppName:      konf.NamaAplikasi,
		ErrorHandler: penanganGalat,
	})

	// Middleware aplikasi.
	app.Use(requestid.New())
	app.Use(logger.New())
	app.Use(recoverer.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization", "X-API-Key"},
	}))
	app.Use(middleware.WaktuProses())

	// Mendaftarkan seluruh endpoint API.
	router.Daftarkan(app, konf.ApiKey)

	// Penanganan endpoint yang tidak ditemukan.
	app.Use(func(c fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Endpoint tidak tersedia",
		})
	})

	log.Println("Server berjalan pada port:", konf.Port)

	if err := app.Listen(":" + konf.Port); err != nil {
		log.Fatal("Gagal menjalankan server: ", err)
	}
}

// penanganGalat menangani kesalahan aplikasi secara terstruktur.
func penanganGalat(c fiber.Ctx, err error) error {
	kode := fiber.StatusInternalServerError
	pesan := "Terjadi kesalahan pada server"

	var galatFiber *fiber.Error

	if errors.As(err, &galatFiber) {
		kode = galatFiber.Code

		// Kesalahan dari client (4xx) boleh menampilkan pesan.
		if kode < fiber.StatusInternalServerError {
			pesan = galatFiber.Message
		} else {
			// Detail kesalahan server hanya dicatat di terminal.
			log.Printf("Kesalahan internal server: %v", err)
		}
	} else {
		// Kesalahan yang tidak dikenali dicatat di terminal.
		log.Printf("Kesalahan internal server: %v", err)
	}

	// Client hanya menerima pesan yang aman.
	return c.Status(kode).JSON(fiber.Map{
		"sukses": false,
		"pesan":  pesan,
	})
}
