package handler

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"

	"github.com/openresourcebuild/openresourcebuild/internal/views"
)

// LoginPage renders the login form. A visitor with an authenticated
// session is sent straight to /v1/ instead.
func (h *Handlers) LoginPage(c fiber.Ctx) error {
	if session.FromContext(c).Get(sessionUsernameKey) != nil {
		return views.Redirect(c, "/v1/")
	}

	return views.Render(c, "login", fiber.Map{
		"title":   "openresourcebuild — Sign in",
		"error":   c.Query("error") == "1",
		"islogin": true,
	})
}

// Login verifies the submitted credentials against PAM and, on success,
// starts an authenticated session.
func (h *Handlers) Login(c fiber.Ctx) error {
	username := c.FormValue("username")
	password := c.FormValue("password")

	if err := h.Auth.Authenticate(username, password, c.IP()); err != nil {
		slog.Warn("login failed", "username", username, "error", err)
		return views.Redirect(c, "/login?error=1")
	}

	m := session.FromContext(c)
	// Regenerate the session ID on privilege change to prevent session
	// fixation: an attacker who set a victim's session cookie before login
	// must not inherit the now-authenticated session.
	if err := m.Regenerate(); err != nil {
		return err
	}
	m.Set(sessionUsernameKey, username)

	return views.Redirect(c, "/v1/")
}
