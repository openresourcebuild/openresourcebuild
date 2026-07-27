package oerrors

import (
	"errors"
	"testing"
)

func TestE_FieldAssignmentByType(t *testing.T) {
	sentinel := errors.New("boom")
	err := E(Op("pkg.Func"), KindPermission, sentinel)

	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("E() did not return an *Error, got %T", err)
	}
	if e.Op != "pkg.Func" {
		t.Errorf("Op = %q, want %q", e.Op, "pkg.Func")
	}
	if e.Kind != KindPermission {
		t.Errorf("Kind = %v, want %v", e.Kind, KindPermission)
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("errors.Is(err, sentinel) = false, want true")
	}
}

func TestE_StringArgWrapped(t *testing.T) {
	err := E(Op("pkg.Func"), "something went wrong")
	if got, want := err.Error(), "pkg.Func: something went wrong"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestE_NestedErrorPreservesChain(t *testing.T) {
	sentinel := errors.New("root cause")
	inner := E(Op("pkg.inner"), KindInvalidInput, sentinel)
	outer := E(Op("pkg.outer"), KindInternal, inner)

	if !errors.Is(outer, sentinel) {
		t.Errorf("errors.Is(outer, sentinel) = false, want true")
	}

	// Copying on wrap must not let mutating the inner *Error we passed in
	// affect what's stored on outer.
	innerErr := inner.(*Error)
	innerErr.Kind = KindUnavailable
	if KindOf(outer) != KindInternal {
		t.Errorf("KindOf(outer) = %v, want %v (outer's Kind should win and be immune to later mutation of inner)", KindOf(outer), KindInternal)
	}
}

func TestE_PanicsOnNoArgs(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("E() with no args did not panic")
		}
	}()
	E()
}

func TestE_PanicsOnBadArgType(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("E() with bad arg type did not panic")
		}
	}()
	E(42)
}

func TestKindOf(t *testing.T) {
	if got := KindOf(nil); got != KindUnknown {
		t.Errorf("KindOf(nil) = %v, want %v", got, KindUnknown)
	}
	if got := KindOf(errors.New("plain")); got != KindUnknown {
		t.Errorf("KindOf(plain error) = %v, want %v", got, KindUnknown)
	}

	// Outer Kind unset (zero value) should fall through to the wrapped
	// *Error's Kind.
	inner := E(Op("pkg.inner"), KindPermission, errors.New("x"))
	outer := E(Op("pkg.outer"), inner) // no Kind supplied for outer
	if got := KindOf(outer); got != KindPermission {
		t.Errorf("KindOf(outer) = %v, want %v", got, KindPermission)
	}
}

func TestIs(t *testing.T) {
	err := E(Op("pkg.Func"), KindUnavailable, errors.New("down"))
	if !Is(KindUnavailable, err) {
		t.Error("Is(KindUnavailable, err) = false, want true")
	}
	if Is(KindPermission, err) {
		t.Error("Is(KindPermission, err) = true, want false")
	}
}

func TestOps(t *testing.T) {
	inner := E(Op("pkg.inner"), errors.New("root"))
	outer := E(Op("pkg.outer"), inner)

	got := Ops(outer)
	want := []Op{"pkg.outer", "pkg.inner"}
	if len(got) != len(want) {
		t.Fatalf("Ops() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Ops()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestKindString(t *testing.T) {
	cases := map[Kind]string{
		KindUnknown:         "unknown",
		KindInvalidInput:    "invalid_input",
		KindUnauthenticated: "unauthenticated",
		KindPermission:      "permission",
		KindUnavailable:     "unavailable",
		KindInternal:        "internal",
		Kind(255):           "unknown",
	}
	for k, want := range cases {
		if got := k.String(); got != want {
			t.Errorf("Kind(%d).String() = %q, want %q", k, got, want)
		}
	}
}
