package pam

import (
	"errors"
	"fmt"

	libpam "github.com/msteinert/pam/v2"

	"github.com/openresourcebuild/openresourcebuild/internal/oerrors"
)

// Sentinel errors returned (wrapped, via errors.Is) by Client methods and
// their package-level equivalents.
//
// Test for these with errors.Is, e.g.:
//
//	if _, err := client.PamAuthenticate(user, pass); err != nil {
//	    if errors.Is(err, pam.ErrInvalidCredentials) {
//	        // wrong username or password
//	    }
//	}
//
// For coarser-grained handling (e.g. "was this the caller's fault?"),
// use oerrors.KindOf(err) instead of enumerating every sentinel below.
var (
	// Input validation. These are returned before any PAM call is made.
	ErrEmptyServiceName  = errors.New("pam: service name must not be empty")
	ErrEmptyUsername     = errors.New("pam: username must not be empty")
	ErrEmptyPassword     = errors.New("pam: password must not be empty")
	ErrPasswordUnchanged = errors.New("pam: new password must differ from the old password")
	ErrInvalidNUL        = errors.New("pam: input must not contain a NUL byte")

	// Outcomes of a PAM operation, classified from the underlying
	// libpam status code. Multiple libpam.Error values can map to the
	// same sentinel here; see classify.
	ErrInvalidCredentials = errors.New("pam: invalid username or password")
	ErrAccountExpired     = errors.New("pam: account has expired")
	ErrAccountUnavailable = errors.New("pam: account is locked, disabled, or its credentials are unavailable")
	ErrPasswordExpired    = errors.New("pam: password has expired and must be changed")
	ErrPasswordRejected   = errors.New("pam: new password was rejected (policy, reuse, or aging restrictions)")
	ErrTooManyAttempts    = errors.New("pam: too many failed attempts")
	ErrPermissionDenied   = errors.New("pam: insufficient privileges to complete the PAM operation")
	ErrConversationFailed = errors.New("pam: PAM sent a message this client doesn't know how to answer")
	ErrServiceUnavailable = errors.New("pam: PAM service is unavailable or misconfigured")
	ErrUnknown            = errors.New("pam: unknown PAM failure")
)

// classify maps a libpam status code to one of the sentinel errors above.
// It never returns nil.
func classify(status libpam.Error) error {
	switch status {
	case libpam.ErrAuth, libpam.ErrUserUnknown:
		return ErrInvalidCredentials
	case libpam.ErrAcctExpired:
		return ErrAccountExpired
	case libpam.ErrNewAuthtokReqd:
		return ErrPasswordExpired
	case libpam.ErrCred, libpam.ErrCredExpired, libpam.ErrCredUnavail, libpam.ErrCredInsufficient:
		return ErrAccountUnavailable
	case libpam.ErrAuthtok, libpam.ErrAuthtokRecovery, libpam.ErrAuthtokExpired,
		libpam.ErrAuthtokLockBusy, libpam.ErrAuthtokDisableAging, libpam.ErrTryAgain:
		return ErrPasswordRejected
	case libpam.ErrMaxtries:
		return ErrTooManyAttempts
	case libpam.ErrPermDenied:
		return ErrPermissionDenied
	case libpam.ErrConv:
		return ErrConversationFailed
	case libpam.ErrOpen, libpam.ErrSymbol, libpam.ErrService, libpam.ErrSystem,
		libpam.ErrModuleUnknown, libpam.ErrAuthinfoUnavail, libpam.ErrAbort,
		libpam.ErrSession, libpam.ErrBuf, libpam.ErrNoModuleData, libpam.ErrIgnore:
		return ErrServiceUnavailable
	default:
		return ErrUnknown
	}
}

// kindFor maps a sentinel error (as returned by classify, or one of the
// input-validation sentinels) to its oerrors.Kind.
func kindFor(sentinel error) oerrors.Kind {
	switch sentinel {
	case ErrEmptyServiceName, ErrEmptyUsername, ErrEmptyPassword, ErrPasswordUnchanged, ErrInvalidNUL:
		return oerrors.KindInvalidInput
	case ErrInvalidCredentials, ErrAccountExpired, ErrAccountUnavailable, ErrPasswordExpired:
		return oerrors.KindUnauthenticated
	case ErrPermissionDenied:
		return oerrors.KindPermission
	case ErrServiceUnavailable:
		return oerrors.KindUnavailable
	case ErrPasswordRejected, ErrTooManyAttempts, ErrConversationFailed:
		return oerrors.KindInvalidInput
	default:
		return oerrors.KindInternal
	}
}

// wrapError classifies err (expected to wrap a libpam.Error) against the
// sentinels above and returns an *oerrors.Error carrying op, the
// resulting Kind, and both the sentinel and the original libpam message
// in its chain (so errors.Is against either the sentinel or, if the
// caller really wants it, libpam.Error still works).
//
// username is included in the error text for operability (it is not
// secret); passwords are never passed to this function or included in
// any error produced by this package.
func wrapError(op oerrors.Op, username string, err error) error {
	if err == nil {
		return nil
	}
	if status, ok := errors.AsType[libpam.Error](err); ok {
		sentinel := classify(status)
		detailed := fmt.Errorf("user %q: %s: %w", username, status.Error(), sentinel)
		return oerrors.E(op, kindFor(sentinel), detailed)
	}
	return oerrors.E(op, oerrors.KindInternal, fmt.Errorf("user %q: %w", username, err))
}
