package pam

import (
	"errors"
	"testing"

	libpam "github.com/msteinert/pam/v2"

	"github.com/openresourcebuild/openresourcebuild/internal/oerrors"
)

// These tests exercise only the pure-Go validation and error-classification
// logic in this package (Client.validate, requireNoNUL, classify,
// kindFor, wrapError). They deliberately never construct a real PAM
// transaction, so they don't require a configured PAM service or root
// privileges — but because this package imports cgo (via
// github.com/msteinert/pam/v2), the package as a whole still only builds
// where PAM headers are present (see doc.go).

func TestPamAuthenticate_InputValidation(t *testing.T) {
	cases := []struct {
		name               string
		client             Client
		username, password string
		wantErr            error
	}{
		{"empty service name", Client{}, "alice", "hunter2", ErrEmptyServiceName},
		{"NUL in service name", Client{ServiceName: "svc\x00"}, "alice", "hunter2", ErrInvalidNUL},
		{"empty username", Client{ServiceName: "svc"}, "", "hunter2", ErrEmptyUsername},
		{"empty password", Client{ServiceName: "svc"}, "alice", "", ErrEmptyPassword},
		{"NUL in username", Client{ServiceName: "svc"}, "ali\x00ce", "hunter2", ErrInvalidNUL},
		{"NUL in password", Client{ServiceName: "svc"}, "alice", "hunter2\x00", ErrInvalidNUL},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.client.PamAuthenticate(tc.username, tc.password)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PamAuthenticate() error = %v, want error wrapping %v", err, tc.wantErr)
			}
		})
	}
}

func TestPamChangePassword_InputValidation(t *testing.T) {
	cases := []struct {
		name                       string
		client                     Client
		username, oldPass, newPass string
		wantErr                    error
	}{
		{"empty service name", Client{}, "alice", "old", "new", ErrEmptyServiceName},
		{"empty username", Client{ServiceName: "svc"}, "", "old", "new", ErrEmptyUsername},
		{"empty old password", Client{ServiceName: "svc"}, "alice", "", "new", ErrEmptyPassword},
		{"empty new password", Client{ServiceName: "svc"}, "alice", "old", "", ErrEmptyPassword},
		{"unchanged password", Client{ServiceName: "svc"}, "alice", "same", "same", ErrPasswordUnchanged},
		{"NUL in new password", Client{ServiceName: "svc"}, "alice", "old", "new\x00", ErrInvalidNUL},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.client.PamChangePassword(tc.username, tc.oldPass, tc.newPass)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PamChangePassword() error = %v, want error wrapping %v", err, tc.wantErr)
			}
		})
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		status libpam.Error
		want   error
	}{
		{libpam.ErrAuth, ErrInvalidCredentials},
		{libpam.ErrUserUnknown, ErrInvalidCredentials},
		{libpam.ErrAcctExpired, ErrAccountExpired},
		{libpam.ErrNewAuthtokReqd, ErrPasswordExpired},
		{libpam.ErrCred, ErrAccountUnavailable},
		{libpam.ErrCredExpired, ErrAccountUnavailable},
		{libpam.ErrAuthtokExpired, ErrPasswordRejected},
		{libpam.ErrTryAgain, ErrPasswordRejected},
		{libpam.ErrMaxtries, ErrTooManyAttempts},
		{libpam.ErrPermDenied, ErrPermissionDenied},
		{libpam.ErrConv, ErrConversationFailed},
		{libpam.ErrService, ErrServiceUnavailable},
		{libpam.Error(-1), ErrUnknown}, // not a real PAM status: must not panic, must fall through
	}
	for _, tc := range cases {
		t.Run(tc.status.Error(), func(t *testing.T) {
			if got := classify(tc.status); got != tc.want {
				t.Errorf("classify(%v) = %v, want %v", tc.status, got, tc.want)
			}
		})
	}
}

func TestWrapError(t *testing.T) {
	err := wrapError("pam.Test", "alice", libpam.ErrAuth)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("errors.Is(err, ErrInvalidCredentials) = false, want true; err = %v", err)
	}
	if got := oerrors.KindOf(err); got != oerrors.KindUnauthenticated {
		t.Errorf("oerrors.KindOf(err) = %v, want %v", got, oerrors.KindUnauthenticated)
	}
	if got := oerrors.Ops(err); len(got) != 1 || got[0] != "pam.Test" {
		t.Errorf("oerrors.Ops(err) = %v, want [pam.Test]", got)
	}
}

func TestWrapError_Nil(t *testing.T) {
	if err := wrapError("pam.Test", "alice", nil); err != nil {
		t.Errorf("wrapError(op, user, nil) = %v, want nil", err)
	}
}

func TestWrapError_NonPAMError(t *testing.T) {
	underlying := errors.New("boom")
	err := wrapError("pam.Test", "alice", underlying)

	if !errors.Is(err, underlying) {
		t.Errorf("errors.Is(err, underlying) = false, want true; err = %v", err)
	}
	if got := oerrors.KindOf(err); got != oerrors.KindInternal {
		t.Errorf("oerrors.KindOf(err) = %v, want %v", got, oerrors.KindInternal)
	}
}

func TestAuthConversation(t *testing.T) {
	conv := authConversation("alice", "hunter2")

	if got, err := conv(libpam.PromptEchoOn, "login: "); err != nil || got != "alice" {
		t.Errorf("PromptEchoOn: got (%q, %v), want (\"alice\", nil)", got, err)
	}
	if got, err := conv(libpam.PromptEchoOff, "Password: "); err != nil || got != "hunter2" {
		t.Errorf("PromptEchoOff: got (%q, %v), want (\"hunter2\", nil)", got, err)
	}
	// Informational/error messages from the stack must not fail the
	// conversation — this is the bug class present in php-pam's
	// chpass_pam_talker (see package docs/commit history).
	if _, err := conv(libpam.TextInfo, "Welcome"); err != nil {
		t.Errorf("TextInfo: err = %v, want nil", err)
	}
	if _, err := conv(libpam.ErrorMsg, "warning"); err != nil {
		t.Errorf("ErrorMsg: err = %v, want nil", err)
	}
}

func TestChangePasswordConversation(t *testing.T) {
	conv := changePasswordConversation("alice", "oldpw", "newpw")

	if got, err := conv(libpam.PromptEchoOn, "login: "); err != nil || got != "alice" {
		t.Errorf("PromptEchoOn: got (%q, %v), want (\"alice\", nil)", got, err)
	}
	// First EchoOff prompt is the current password.
	if got, err := conv(libpam.PromptEchoOff, "Current password: "); err != nil || got != "oldpw" {
		t.Errorf("1st PromptEchoOff: got (%q, %v), want (\"oldpw\", nil)", got, err)
	}
	// Every subsequent EchoOff prompt (new password, and its
	// confirmation) answers with the new password.
	if got, err := conv(libpam.PromptEchoOff, "New password: "); err != nil || got != "newpw" {
		t.Errorf("2nd PromptEchoOff: got (%q, %v), want (\"newpw\", nil)", got, err)
	}
	if got, err := conv(libpam.PromptEchoOff, "Retype new password: "); err != nil || got != "newpw" {
		t.Errorf("3rd PromptEchoOff: got (%q, %v), want (\"newpw\", nil)", got, err)
	}
	if _, err := conv(libpam.TextInfo, "password updated"); err != nil {
		t.Errorf("TextInfo: err = %v, want nil", err)
	}
}
