package handler

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"github.com/openresourcebuild/openresourcebuild/internal/views"
)

// changePasswordPath is the authenticated route both handlers below serve;
// named once so redirects can't drift from the route registered in
// internal/server/route.go.
const changePasswordPath = "/v1/accounts/change-password"

// ChangePasswordPage renders the change-password form for the
// authenticated user. RequireAuth guarantees a session is present.
func (h *Handlers) ChangePasswordPage(c fiber.Ctx) error {
	return views.Render(c, "change_password", fiber.Map{
		"title":   "openresourcebuild — Change password",
		"error":   c.Query("error"),
		"success": c.Query("success") == "1",
	})
}

// ChangePassword verifies the submitted current password and, if it
// matches and the new password confirmation agrees, changes it via PAM.
func (h *Handlers) ChangePassword(c fiber.Ctx) error {
	username, _ := c.Locals(localsUsernameKey).(string)

	currentPassword := c.FormValue("current_password")
	newPassword := c.FormValue("new_password")
	confirmPassword := c.FormValue("confirm_password")

	if newPassword != confirmPassword {
		return views.Redirect(c, changePasswordPath+"?error=mismatch")
	}

	if err := h.Auth.ChangePassword(username, currentPassword, newPassword, c.IP()); err != nil {
		slog.Warn("change password failed", "username", username, "error", err)
		return views.Redirect(c, changePasswordPath+"?error=1")
	}

	return views.Redirect(c, changePasswordPath+"?success=1")
}
