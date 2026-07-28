// Package auth adapts internal/pkg/pam into the small, request-shaped
// interface openresourcebuild's HTTP layer needs: bind once to a PAM service at
// startup, then authenticate one username/password pair per request.
//
// It deliberately does not re-implement anything pam already does —
// input validation, error classification, and the PAM transaction
// lifecycle all live there. This package only fixes the service name in
// place so handlers don't have to thread it through on every call.
package auth

import (
	"fmt"

	"github.com/openresourcebuild/openresourcebuild/internal/oerrors"
	"github.com/openresourcebuild/openresourcebuild/internal/pkg/pam"
)

// Authenticator verifies credentials against a fixed PAM service. The
// zero value is not usable; construct one with New.
//
// An Authenticator holds no per-request state and is safe for concurrent
// use — see pam.Client's doc comment for why.
type Authenticator struct {
	client *pam.Client
}

// New builds an Authenticator bound to serviceName, which must name a
// configured PAM service (a file under /etc/pam.d/).
func New(serviceName string) (*Authenticator, error) {
	const op oerrors.Op = "auth.New"

	if serviceName == "" {
		return nil, oerrors.E(op, oerrors.KindInvalidInput, fmt.Errorf("PAM service name must not be empty"))
	}
	return &Authenticator{client: &pam.Client{ServiceName: serviceName}}, nil
}

// Authenticate verifies username/password against the configured PAM
// service, including account-management checks (expiry, lockout, etc).
// remoteHost, if non-empty, is recorded on the PAM transaction (PAM_RHOST)
// for modules that do host-based policy or audit logging; pass the
// originating request's address (e.g. fiber.Ctx.IP()).
//
// The returned error, on failure, wraps one of pam's sentinel errors —
// see errors.Is against e.g. pam.ErrInvalidCredentials — or the coarser
// oerrors.KindOf(err) for callers that don't need to distinguish which.
func (a *Authenticator) Authenticate(username, password, remoteHost string) error {
	client := *a.client
	client.RemoteHost = remoteHost
	_, err := client.PamAuthenticate(username, password)
	return err
}

// ChangePassword verifies username's current password (oldPassword) and,
// if it matches, changes the account's password to newPassword by
// running the configured PAM service's password stack. remoteHost is
// recorded the same way as in Authenticate.
//
// oldPassword and newPassword must differ; policy modules configured in
// the PAM service's password stack (length, complexity, reuse, minimum
// age) may reject newPassword — see pam.ErrPasswordRejected.
func (a *Authenticator) ChangePassword(username, oldPassword, newPassword, remoteHost string) error {
	client := *a.client
	client.RemoteHost = remoteHost
	return client.PamChangePassword(username, oldPassword, newPassword)
}
