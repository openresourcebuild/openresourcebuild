// Package handler implements openresourcebuild's HTTP handlers, one page per file.
// Handlers never write a response directly (no c.Render, c.Redirect, or
// c.Status) — everything goes through internal/views so status codes and
// templates stay standardized across pages.
package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"

	"github.com/openresourcebuild/openresourcebuild/internal/auth"
	"github.com/openresourcebuild/openresourcebuild/internal/views"
)

// sessionUsernameKey is the session data key holding the authenticated
// username; its presence is what RequireAuth checks.
const sessionUsernameKey = "username"

// localsUsernameKey exposes the authenticated username (set by
// RequireAuth) to protected handlers without them reaching back into the
// session.
const localsUsernameKey = "username"

// Handlers holds the dependencies openresourcebuild's page handlers need.
type Handlers struct {
	Auth              *auth.Authenticator
	SessionMiddleware fiber.Handler
}

// New builds a Handlers bound to the given authenticator and session
// middleware.
func New(authenticator *auth.Authenticator, sessionMiddleware fiber.Handler) *Handlers {
	return &Handlers{
		Auth:              authenticator,
		SessionMiddleware: sessionMiddleware,
	}
}

// RequireAuth gates a route group behind a valid session, sending
// anonymous visitors to the login page. Shared by every protected page.
func (h *Handlers) RequireAuth(c fiber.Ctx) error {
	username, _ := session.FromContext(c).Get(sessionUsernameKey).(string)
	if username == "" {
		return views.Redirect(c, "/login")
	}

	c.Locals(localsUsernameKey, username)
	return c.Next()
}
