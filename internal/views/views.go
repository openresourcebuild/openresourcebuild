// Package views is the single channel through which openresourcebuild's HTTP handlers
// produce a response — rendered page, redirect, or error. Handlers must
// not call c.Render, c.Redirect, or c.Status directly; going through this
// package keeps status codes and templates consistent instead of each
// handler picking its own.
package views

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"
)

// Render renders the named template with a 200 OK. Pages get the shared
// header/sidebar layout (see index.html) unless data sets "islogin" to
// true, which is reserved for the bare login page.
func Render(c fiber.Ctx, name string, data fiber.Map) error {
	return render(c, fiber.StatusOK, name, data)
}

// render fills in defaults every template can rely on, then hands off to
// Fiber's renderer. Shared by Render and errorPage so the "islogin"
// default only lives in one place.
func render(c fiber.Ctx, status int, name string, data fiber.Map) error {
	if _, ok := data["islogin"]; !ok {
		data["islogin"] = false
	}
	return c.Status(status).Render(name, data)
}

// Redirect sends a 303 See Other to location. 303 is the correct status
// for a post-then-redirect flow (login, logout) and works equally well
// for plain navigational redirects.
func Redirect(c fiber.Ctx, location string) error {
	return c.Redirect().Status(fiber.StatusSeeOther).To(location)
}

// ErrorHandler is openresourcebuild's fiber.Config.ErrorHandler. Every error a handler
// returns, every panic the recover middleware catches, and every
// unmatched route is funneled through here and comes out as one of the
// pages below — no path can leak Fiber's default plaintext error output.
func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if ferr, ok := errors.AsType[*fiber.Error](err); ok {
		code = ferr.Code
	}

	switch code {
	case fiber.StatusBadRequest:
		return BadRequest(c)
	case fiber.StatusUnauthorized:
		return Unauthorized(c)
	case fiber.StatusForbidden:
		return Forbidden(c)
	case fiber.StatusNotFound:
		return RecordNotFound(c)
	case fiber.StatusConflict:
		return Conflict(c)
	default:
		return InternalServerError(c, err)
	}
}

// errorPage renders openresourcebuild's shared error template at the given status.
func errorPage(c fiber.Ctx, status int, title, message string) error {
	return render(c, status, "error", fiber.Map{
		"title":   title,
		"message": message,
	})
}

// BadRequest renders a 400 page for a malformed request.
func BadRequest(c fiber.Ctx) error {
	return errorPage(c, fiber.StatusBadRequest, "Bad request", "The request was invalid and could not be processed.")
}

// InvalidParams renders a 400 page for request parameters that failed
// validation. Distinct from BadRequest so handlers can be specific about
// which condition they hit; ErrorHandler's generic 400 dispatch uses
// BadRequest.
func InvalidParams(c fiber.Ctx) error {
	return errorPage(c, fiber.StatusBadRequest, "Invalid parameters", "The request parameters were invalid.")
}

// Unauthorized renders a 401 page: the visitor must authenticate.
func Unauthorized(c fiber.Ctx) error {
	return errorPage(c, fiber.StatusUnauthorized, "Unauthorized", "You need to sign in to access this resource.")
}

// Forbidden renders a 403 page: the visitor is authenticated but not
// permitted.
func Forbidden(c fiber.Ctx) error {
	return errorPage(c, fiber.StatusForbidden, "Forbidden", "You don't have permission to access this resource.")
}

// RecordNotFound renders a 404 page.
func RecordNotFound(c fiber.Ctx) error {
	return errorPage(c, fiber.StatusNotFound, "Not found", "The requested resource was not found.")
}

// Conflict renders a 409 page.
func Conflict(c fiber.Ctx) error {
	return errorPage(c, fiber.StatusConflict, "Conflict", "The request could not be completed due to a conflict with the current state of the resource.")
}

// InternalServerError logs err and renders a generic 500 page. The
// underlying error is never shown to the visitor.
func InternalServerError(c fiber.Ctx, err error) error {
	slog.Error("internal server error", "error", err, "path", c.Path())
	return errorPage(c, fiber.StatusInternalServerError, "Something went wrong", "An internal error occurred. Please try again later.")
}
