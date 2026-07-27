package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"

	"github.com/openresourcebuild/openresourcebuild/internal/views"
)

// Logout ends the current session and returns to the login page.
func (h *Handlers) Logout(c fiber.Ctx) error {
	if err := session.FromContext(c).Destroy(); err != nil {
		return err
	}
	return views.Redirect(c, "/login")
}
