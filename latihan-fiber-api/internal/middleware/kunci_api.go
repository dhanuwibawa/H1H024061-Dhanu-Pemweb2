package middleware

import "github.com/gofiber/fiber/v3"

func KunciApi(kunciBenar string) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Jika API Key belum dikonfigurasi, lewati pemeriksaan.
		if kunciBenar == "" {
			return c.Next()
		}

		apiKey := c.Get("X-Api-Key")

		if apiKey != kunciBenar {
			return fiber.NewError(
				fiber.StatusUnauthorized,
				"API Key tidak valid",
			)
		}

		return c.Next()
	}
}
