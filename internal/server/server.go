// Package server wires openresourcebuild's HTTP surface: middleware, routing, and the
// Fiber app's lifecycle.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/encryptcookie"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/fiber/v3/middleware/static"
	html "github.com/gofiber/template/html/v3"

	"github.com/openresourcebuild/openresourcebuild/config"
	"github.com/openresourcebuild/openresourcebuild/internal/auth"
	"github.com/openresourcebuild/openresourcebuild/internal/handler"
	"github.com/openresourcebuild/openresourcebuild/internal/views"
	"github.com/openresourcebuild/openresourcebuild/web"
)

// Timeouts guard against slow/stalled clients holding connections open
// indefinitely; there's no per-route reason to override them yet, so
// they're fixed here rather than exposed as config knobs.
const (
	readTimeout  = 10 * time.Second
	writeTimeout = 10 * time.Second
	idleTimeout  = 60 * time.Second
)

// Server serves openresourcebuild's web UI.
type Server struct {
	app *fiber.App
}

// New builds a Server with its templates loaded and middleware/routes
// registered. It does not start listening — call Run for that.
func New(logger *slog.Logger) (*Server, error) {
	engine := html.NewFileSystem(http.FS(web.Templates()), ".html")
	if err := engine.Load(); err != nil {
		return nil, fmt.Errorf("server: load templates: %w", err)
	}

	authenticator, err := auth.New(config.PAMService)
	if err != nil {
		return nil, fmt.Errorf("server: init authenticator: %w", err)
	}

	app := fiber.New(fiber.Config{
		Views:         engine,
		ViewsLayout:   "index",
		CaseSensitive: true,
		StrictRouting: true,
		ServerHeader:  "openresourcebuild",
		AppName:       "openresourcebuild UI",
		ReadTimeout:   readTimeout,
		WriteTimeout:  writeTimeout,
		IdleTimeout:   idleTimeout,
		ErrorHandler:  views.ErrorHandler,
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(encryptcookie.New(encryptcookie.Config{
		Key: cookieSecret(logger),
	}))
	app.Use("/static", static.New("", static.Config{FS: web.Static()}))

	// Session storage defaults to Fiber's in-memory store; swap in a
	// persistent Storage implementation once sessions need to survive a
	// restart.
	sessionMiddleware := session.New(session.Config{
		CookieHTTPOnly: true,
	})

	registerRoutes(app, handler.New(authenticator, sessionMiddleware))

	return &Server{app: app}, nil
}

// cookieSecret returns the configured cookie-encryption key, generating a
// throwaway one if none is set. See config.CookieSecret's doc comment for
// what a missing one costs.
func cookieSecret(logger *slog.Logger) string {
	if config.CookieSecret != "" {
		return config.CookieSecret
	}
	logger.Warn("no cookie_secret configured; using an ephemeral key for this run — sessions will not survive a restart")
	return encryptcookie.GenerateKey(32)
}

// Run starts the HTTP server on addr and blocks until ctx is canceled, at
// which point it shuts down gracefully, waiting for in-flight requests to
// finish.
func (s *Server) Run(ctx context.Context, addr string) error {
	if err := s.app.Listen(normalizeAddr(addr), fiber.ListenConfig{
		GracefulContext: ctx,
	}); err != nil {
		return fmt.Errorf("server: listen on %s: %w", addr, err)
	}
	return nil
}

// normalizeAddr accepts either a bare port ("8080") or a full host:port
// pair, binding all interfaces when only a port is given.
func normalizeAddr(addr string) string {
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return addr
	}
	return net.JoinHostPort("", addr)
}
