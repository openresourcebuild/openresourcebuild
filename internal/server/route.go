package server

import (
	"github.com/gofiber/fiber/v3"

	"github.com/openresourcebuild/openresourcebuild/internal/handler"
)

// registerRoutes wires openresourcebuild's HTTP routes onto app. Handler logic lives
// in internal/handler; this function only maps paths to it.
func registerRoutes(app *fiber.App, h *handler.Handlers) {
	app.Get("/healthz", handler.Healthz)

	app.Get("/login", h.SessionMiddleware, h.LoginPage)
	app.Post("/login", h.SessionMiddleware, h.Login)
	app.Post("/logout", h.SessionMiddleware, h.Logout)

	v1 := app.Group("/v1", h.SessionMiddleware, h.RequireAuth)
	v1.Get("/", h.Home)
	v1.Get("/accounts/change-password", h.ChangePasswordPage)
	v1.Post("/accounts/change-password", h.ChangePassword)
}
