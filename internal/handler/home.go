package handler

import (
	"github.com/gofiber/fiber/v3"

	"github.com/openresourcebuild/openresourcebuild/internal/views"
)

// Home renders the authenticated dashboard.
func (h *Handlers) Home(c fiber.Ctx) error {
	return views.Render(c, "home", fiber.Map{
		"title":    "openresourcebuild",
		"username": c.Locals(localsUsernameKey),
	})
}
