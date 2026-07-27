package pam

import (
	"fmt"
	"strings"

	libpam "github.com/msteinert/pam/v2"

	"github.com/openresourcebuild/openresourcebuild/internal/oerrors"
)

// AuthResult is the outcome of a successful PamAuthenticate call.
type AuthResult struct {
	// Username is the account that was authenticated.
	Username string
	// AccountVerified reports whether the PAM account-management stack
	// (pam_acct_mgmt, e.g. expiry/lockout/time-of-day checks) was also
	// run and passed. It is false only when Client.SkipAccountCheck is
	// set; when true, PamAuthenticate would have returned an error
	// instead of a result with AccountVerified: false.
	AccountVerified bool
}

// Client authenticates users and changes passwords against a PAM service,
// mirroring the shape of net/http.Client: a small, reusable, safe-for-
// concurrent-use configuration value whose methods do the work, plus
// package-level PamAuthenticate/PamChangePassword functions for the
// common case of a one-off call.
//
// The zero Client is not usable: ServiceName must be set. Unlike
// net/http.Client, there is no sane default service name to fall back to
// — silently guessing one could authenticate a request against the wrong
// PAM stack, so an empty ServiceName is a validation error rather than a
// default.
//
// A Client holds no PAM handle and can be safely reused and called
// concurrently: every PamAuthenticate/PamChangePassword call opens and
// closes its own PAM transaction. See the package doc for why the PAM
// transaction itself must never be cached or shared across calls.
type Client struct {
	// ServiceName is the PAM service to authenticate against; it must
	// match a file under /etc/pam.d/ (or an equivalent PAM config
	// source) defining the auth/account/password stacks to use.
	// Required.
	ServiceName string

	// RemoteHost, if set, is recorded on the PAM transaction as
	// PAM_RHOST (e.g. the originating client's address). It's used by
	// PAM modules that do host-based policy or logging, such as
	// pam_access or audit modules. Optional.
	RemoteHost string

	// SkipAccountCheck disables the pam_acct_mgmt call that
	// PamAuthenticate otherwise runs after a successful
	// pam_authenticate. Leave this false unless you have a specific
	// reason to skip account-validity checks (expiry, lockout, etc) —
	// skipping it means a correct password can succeed even for an
	// expired or locked account.
	SkipAccountCheck bool
}

// validate checks fields common to every Client method call.
func (c *Client) validate(op oerrors.Op) error {
	if c.ServiceName == "" {
		return oerrors.E(op, kindFor(ErrEmptyServiceName), ErrEmptyServiceName)
	}
	return requireNoNUL(op, "service name", c.ServiceName)
}

// requireNoNUL rejects strings containing a NUL byte before they reach
// cgo. C strings are NUL-terminated, so a Go string like "goodpw\x00 anything"
// would silently be truncated to "goodpw" by the C bridge — letting a
// caller who compared the full Go string elsewhere (e.g. against a
// database value) authenticate with a different, shorter secret than the
// one that was actually validated. Rejecting the input outright avoids
// that class of bug.
func requireNoNUL(op oerrors.Op, field, value string) error {
	if strings.IndexByte(value, 0) >= 0 {
		return oerrors.E(op, kindFor(ErrInvalidNUL), fmt.Errorf("%s: %w", field, ErrInvalidNUL))
	}
	return nil
}

// PamAuthenticate authenticates username/password against c.ServiceName.
//
// It runs pam_authenticate, and then — unless c.SkipAccountCheck is set —
// pam_acct_mgmt, so that a correct password for an expired or locked
// account is reported as failure rather than success. Both calls use the
// PAM_DISALLOW_NULL_AUTHTOK flag, so an empty password stored in the
// backend is never treated as "no password required."
//
// On failure, the returned error wraps one of this package's sentinel
// errors (see errors.Is); on success, err is nil and the returned
// *AuthResult is non-nil.
func (c *Client) PamAuthenticate(username, password string) (*AuthResult, error) {
	const op oerrors.Op = "pam.Client.PamAuthenticate"

	if err := c.validate(op); err != nil {
		return nil, err
	}
	if username == "" {
		return nil, oerrors.E(op, kindFor(ErrEmptyUsername), ErrEmptyUsername)
	}
	if password == "" {
		return nil, oerrors.E(op, kindFor(ErrEmptyPassword), ErrEmptyPassword)
	}
	if err := requireNoNUL(op, "username", username); err != nil {
		return nil, err
	}
	if err := requireNoNUL(op, "password", password); err != nil {
		return nil, err
	}

	tx, err := libpam.StartFunc(c.ServiceName, username, authConversation(username, password))
	if err != nil {
		return nil, wrapError(op, username, err)
	}
	defer func() {
		// Best-effort cleanup: the auth decision above is already
		// final, and a failure here doesn't change that outcome, so
		// it isn't propagated to the caller.
		_ = tx.End()
	}()

	if c.RemoteHost != "" {
		if err := tx.SetItem(libpam.Rhost, c.RemoteHost); err != nil {
			return nil, wrapError(op, username, err)
		}
	}

	if err := tx.Authenticate(libpam.DisallowNullAuthtok); err != nil {
		return nil, wrapError(op, username, err)
	}

	result := &AuthResult{Username: username}

	if !c.SkipAccountCheck {
		if err := tx.AcctMgmt(libpam.DisallowNullAuthtok); err != nil {
			return nil, wrapError(op, username, err)
		}
		result.AccountVerified = true
	}

	return result, nil
}

// PamChangePassword authenticates username with oldPassword and, if that
// succeeds, changes the account's password to newPassword by running
// PAM's password stack (pam_chauthtok). Policy modules configured in that
// stack (minimum length, complexity, history/reuse, minimum age) run as
// part of this call and can reject newPassword; see ErrPasswordRejected.
//
// oldPassword and newPassword must differ; PAM's password stack is
// exercised either way, but rejecting an unchanged password up front
// avoids a confusing "success" that changed nothing.
func (c *Client) PamChangePassword(username, oldPassword, newPassword string) error {
	const op oerrors.Op = "pam.Client.PamChangePassword"

	if err := c.validate(op); err != nil {
		return err
	}
	if username == "" {
		return oerrors.E(op, kindFor(ErrEmptyUsername), ErrEmptyUsername)
	}
	if oldPassword == "" || newPassword == "" {
		return oerrors.E(op, kindFor(ErrEmptyPassword), ErrEmptyPassword)
	}
	if oldPassword == newPassword {
		return oerrors.E(op, kindFor(ErrPasswordUnchanged), ErrPasswordUnchanged)
	}
	for _, f := range [...]struct{ name, value string }{
		{"username", username},
		{"old password", oldPassword},
		{"new password", newPassword},
	} {
		if err := requireNoNUL(op, f.name, f.value); err != nil {
			return err
		}
	}

	tx, err := libpam.StartFunc(c.ServiceName, username, changePasswordConversation(username, oldPassword, newPassword))
	if err != nil {
		return wrapError(op, username, err)
	}
	defer func() {
		_ = tx.End()
	}()

	if c.RemoteHost != "" {
		if err := tx.SetItem(libpam.Rhost, c.RemoteHost); err != nil {
			return wrapError(op, username, err)
		}
	}

	// Verify the caller actually knows the current password before
	// attempting to change it; this mirrors the underlying PAM
	// application contract (pam_chauthtok does not itself re-verify the
	// old password).
	if err := tx.Authenticate(libpam.DisallowNullAuthtok); err != nil {
		return wrapError(op, username, err)
	}

	if err := tx.ChangeAuthTok(0); err != nil {
		return wrapError(op, username, err)
	}

	return nil
}

// authConversation returns a PAM conversation handler that answers
// username/password prompts from the given credentials and does not fail
// on informational messages from the PAM stack.
func authConversation(username, password string) func(libpam.Style, string) (string, error) {
	return func(style libpam.Style, _ string) (string, error) {
		switch style {
		case libpam.PromptEchoOn:
			return username, nil
		case libpam.PromptEchoOff:
			return password, nil
		case libpam.ErrorMsg, libpam.TextInfo:
			// The PAM stack is telling the user something (e.g. a
			// motd, a warning), not asking a question; there's
			// nothing to answer, and failing here would abort an
			// otherwise-successful transaction over a message
			// that was never a prompt.
			return "", nil
		default:
			return "", ErrConversationFailed
		}
	}
}

// changePasswordConversation returns a PAM conversation handler for a
// password-change transaction. PAM's password stack conventionally asks
// for the current password once and the new password twice (entry plus
// confirmation); this handler answers every PromptEchoOff prompt after
// the first with newPassword, which satisfies that pattern regardless of
// exactly how many times the stack confirms the new password.
func changePasswordConversation(username, oldPassword, newPassword string) func(libpam.Style, string) (string, error) {
	asked := 0
	return func(style libpam.Style, _ string) (string, error) {
		switch style {
		case libpam.PromptEchoOn:
			return username, nil
		case libpam.PromptEchoOff:
			asked++
			if asked == 1 {
				return oldPassword, nil
			}
			return newPassword, nil
		case libpam.ErrorMsg, libpam.TextInfo:
			return "", nil
		default:
			return "", ErrConversationFailed
		}
	}
}

// PamAuthenticate is a convenience wrapper equivalent to:
//
//	(&Client{ServiceName: serviceName}).PamAuthenticate(username, password)
//
// Use a *Client directly (with RemoteHost and/or SkipAccountCheck set)
// when you need more than a one-off call with defaults.
func PamAuthenticate(serviceName, username, password string) (*AuthResult, error) {
	return (&Client{ServiceName: serviceName}).PamAuthenticate(username, password)
}

// PamChangePassword is a convenience wrapper equivalent to:
//
//	(&Client{ServiceName: serviceName}).PamChangePassword(username, oldPassword, newPassword)
func PamChangePassword(serviceName, username, oldPassword, newPassword string) error {
	return (&Client{ServiceName: serviceName}).PamChangePassword(username, oldPassword, newPassword)
}
