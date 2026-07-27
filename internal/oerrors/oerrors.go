// Package oerrors provides openresourcebuild's structured application error type.
//
// It is named oerrors (not errors) so that packages can import it as a
// drop-in alongside the standard library "errors" package without an
// import alias or name collision.
//
// The pattern is deliberately small and modeled on the well-known Upspin error design
// an *Error carries the operation that failed (Op), a coarse-grained category
// (Kind) that callers can branch on without knowing package internals,
// and the underlying error it wraps. Construct one with E:
//
//	const op oerrors.Op = "pam.Client.PamAuthenticate"
//	return oerrors.E(op, oerrors.KindInvalidInput, ErrEmptyUsername)
//
// *Error implements Unwrap, so callers can keep using errors.Is and
// errors.As against sentinel errors from the originating package; Kind
// and Ops exist for callers who only want the coarse category or the
// call chain, without needing to know every sentinel a package defines.
package oerrors

import (
	"errors"
	"fmt"
	"strings"
)

// Kind is a coarse-grained, package-agnostic category of failure. Callers
// that only need to decide "is this retryable / a client mistake / a
// permission problem" should branch on Kind rather than on package-level
// sentinel errors, which may be numerous and package-specific.
type Kind uint8

// Recognized error kinds. KindUnknown is the zero value: an *Error built
// without an explicit Kind reports KindUnknown, and KindOf returns
// KindUnknown for any error that carries no *Error in its chain.
const (
	KindUnknown Kind = iota
	// KindInvalidInput means the caller supplied a malformed, empty, or
	// otherwise invalid argument. Retrying with the same input will
	// always fail again.
	KindInvalidInput
	// KindUnauthenticated means credentials were supplied but rejected,
	// or the resource they identify is no longer usable (expired,
	// locked, etc).
	KindUnauthenticated
	// KindPermission means the caller lacks the privileges required to
	// perform the operation, independent of whether the credentials
	// themselves are valid.
	KindPermission
	// KindUnavailable means a downstream dependency (a service, module,
	// or backend) could not be reached or is misconfigured. Retrying
	// later may succeed.
	KindUnavailable
	// KindInternal means the failure is a bug or unexpected condition
	// internal to the package, not something the caller can fix by
	// changing its input.
	KindInternal
)

func (k Kind) String() string {
	switch k {
	case KindInvalidInput:
		return "invalid_input"
	case KindUnauthenticated:
		return "unauthenticated"
	case KindPermission:
		return "permission"
	case KindUnavailable:
		return "unavailable"
	case KindInternal:
		return "internal"
	default:
		return "unknown"
	}
}

// Op identifies the operation that produced an error, conventionally
// "package.Type.Method" or "package.Func", e.g. "pam.Client.PamAuthenticate".
type Op string

// Error is openresourcebuild's structured error type. Zero or more fields may be unset;
// use E to construct one, not a struct literal.
type Error struct {
	Op   Op
	Kind Kind
	Err  error
}

// Error implements the error interface. It reports the innermost message
// in the chain together with the outermost operation, e.g.:
//
//	pam.Client.PamAuthenticate: user "alice": authentication failure: pam: invalid username or password
func (e *Error) Error() string {
	var b strings.Builder
	if e.Op != "" {
		b.WriteString(string(e.Op))
	}
	if e.Err != nil {
		if b.Len() > 0 {
			b.WriteString(": ")
		}
		b.WriteString(e.Err.Error())
	}
	if b.Len() == 0 {
		return e.Kind.String()
	}
	return b.String()
}

// Unwrap allows errors.Is and errors.As to see through *Error to the
// error it wraps.
func (e *Error) Unwrap() error {
	return e.Err
}

// E builds an *Error from its arguments. Each argument's type determines
// which field it sets:
//
//	Op      sets Op
//	Kind    sets Kind
//	error   sets Err (if it is itself an *oerrors.Error, it is copied so
//	        the original is not mutated by later wrapping)
//	string  is wrapped with errors.New and sets Err
//
// E panics if called with no arguments or with an argument of any other
// type; both are programmer errors caught during development/testing,
// not conditions callers of the resulting error need to handle.
func E(args ...any) error {
	if len(args) == 0 {
		panic("oerrors.E: called with no arguments")
	}
	e := &Error{}
	for _, arg := range args {
		switch a := arg.(type) {
		case Op:
			e.Op = a
		case Kind:
			e.Kind = a
		case *Error:
			cp := *a
			e.Err = &cp
		case error:
			e.Err = a
		case string:
			e.Err = errors.New(a)
		default:
			panic(fmt.Sprintf("oerrors.E: bad argument type %T", arg))
		}
	}
	return e
}

// KindOf walks err's chain looking for the first *Error carrying a
// non-zero Kind, and returns it. It returns KindUnknown if err is nil or
// no wrapped *Error sets a Kind.
func KindOf(err error) Kind {
	for err != nil {
		if e, ok := err.(*Error); ok {
			if e.Kind != KindUnknown {
				return e.Kind
			}
			err = e.Err
			continue
		}
		err = errors.Unwrap(err)
	}
	return KindUnknown
}

// Is reports whether err's chain carries the given Kind. It is a
// convenience for KindOf(err) == kind.
func Is(kind Kind, err error) bool {
	return KindOf(err) == kind
}

// Ops returns the chain of operations recorded on err, outermost first,
// by walking wrapped *Error values. It is intended for diagnostics/logs,
// not for control flow.
func Ops(err error) []Op {
	var ops []Op
	for err != nil {
		e, ok := err.(*Error)
		if !ok {
			err = errors.Unwrap(err)
			continue
		}
		if e.Op != "" {
			ops = append(ops, e.Op)
		}
		err = e.Err
	}
	return ops
}
