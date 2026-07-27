package pam_test

import (
	"errors"
	"fmt"

	"github.com/openresourcebuild/openresourcebuild/internal/pkg/pam"
)

// ExamplePamAuthenticate shows the one-off convenience form: authenticate
// against a PAM service using default settings (account management is
// checked). Examples without an "Output:" comment are compiled but not
// executed by `go test` — this one can't run for real without a live PAM
// service and system account, but it does prove the code compiles and
// shows the intended call shape and error handling.
func ExamplePamAuthenticate() {
	result, err := pam.PamAuthenticate("openresourcebuild", "alice", "qwerty123")
	if err != nil {
		switch {
		case errors.Is(err, pam.ErrInvalidCredentials):
			fmt.Println("invalid username or password")
		case errors.Is(err, pam.ErrAccountExpired):
			fmt.Println("account has expired")
		case errors.Is(err, pam.ErrAccountUnavailable):
			fmt.Println("account is locked or disabled")
		default:
			fmt.Println("authentication error:", err)
		}
		return
	}
	fmt.Printf("authenticated %s (account verified: %v)\n", result.Username, result.AccountVerified)
}

// ExamplePamChangePassword shows changing a user's password. The new
// password is validated by whatever policy modules the PAM service's
// password stack configures (length, complexity, reuse, minimum age).
func ExamplePamChangePassword() {
	err := pam.PamChangePassword("openresourcebuild", "alice", "qwerty123", "asdfgh456")
	if err != nil {
		switch {
		case errors.Is(err, pam.ErrInvalidCredentials):
			fmt.Println("current password is wrong")
		case errors.Is(err, pam.ErrPasswordRejected):
			fmt.Println("new password rejected by policy")
		default:
			fmt.Println("password change failed:", err)
		}
		return
	}
	fmt.Println("password changed")
}
