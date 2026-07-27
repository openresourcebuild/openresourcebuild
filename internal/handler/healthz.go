package handler

import "github.com/gofiber/fiber/v3"

// Healthz is a liveness probe: plain text, not a page, so it
// intentionally bypasses views — a probe wants "ok" with a 200, not HTML.
func Healthz(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).SendString("ok")
}
