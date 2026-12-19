package reqiderr

import (
	"errors"
	"fmt"
	"testing"
)

func TestNewAndErrorFormatting(t *testing.T) {
	cause := errors.New("boom")
	err := New(CodeInvalidUUID, "bad uuid", cause)

	if err.Code != CodeInvalidUUID {
		t.Fatalf("Code = %q, want %q", err.Code, CodeInvalidUUID)
	}
	if err.Message != "bad uuid" {
		t.Fatalf("Message = %q, want %q", err.Message, "bad uuid")
	}
	if err.Cause != cause {
		t.Fatalf("Cause = %v, want %v", err.Cause, cause)
	}
	want := fmt.Sprintf("%s: bad uuid: %v", CodeInvalidUUID, cause)
	if got := err.Error(); got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if got := err.Unwrap(); got != cause {
		t.Fatalf("Unwrap() = %v, want %v", got, cause)
	}

	noCause := New(CodeInvalidID, "missing", nil)
	want = fmt.Sprintf("%s: missing", CodeInvalidID)
	if got := noCause.Error(); got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if noCause.Unwrap() != nil {
		t.Fatalf("Unwrap() = %v, want nil", noCause.Unwrap())
	}
}

func TestNilErrorSafety(t *testing.T) {
	var err *Error
	if got := err.Error(); got != "<nil>" {
		t.Fatalf("nil Error() = %q, want %q", got, "<nil>")
	}
	if got := err.Unwrap(); got != nil {
		t.Fatalf("nil Unwrap() = %v, want nil", got)
	}
	if err.Is(ErrInvalidID) {
		t.Fatal("nil Is() = true, want false")
	}
	if err.Is(nil) {
		t.Fatal("nil Is(nil) = true, want false")
	}
}

func TestIsMatchesCode(t *testing.T) {
	err := New(CodeInvalidID, "custom message", errors.New("cause"))

	if !errors.Is(err, ErrInvalidID) {
		t.Fatalf("errors.Is(%v, ErrInvalidID) = false", err)
	}
	if errors.Is(err, ErrInvalidUUID) {
		t.Fatalf("errors.Is(%v, ErrInvalidUUID) = true", err)
	}
	if err.Is(errors.New("not a coded error")) {
		t.Fatal("Is(non-coded error) = true, want false")
	}
	if err.Is(nil) {
		t.Fatal("Is(nil) = true, want false")
	}

	sameCode := New(CodeInvalidID, "other message", nil)
	if !errors.Is(err, sameCode) {
		t.Fatalf("errors.Is(%v, %v) = false", err, sameCode)
	}
}

func TestWrap(t *testing.T) {
	cause := errors.New("decode failed")
	base := New(CodeInvalidID, "bad id", nil)

	wrapped := Wrap(base, cause)
	if wrapped.Code != base.Code {
		t.Fatalf("Code = %q, want %q", wrapped.Code, base.Code)
	}
	if wrapped.Message != base.Message {
		t.Fatalf("Message = %q, want %q", wrapped.Message, base.Message)
	}
	if wrapped.Cause != cause {
		t.Fatalf("Cause = %v, want %v", wrapped.Cause, cause)
	}
	if !errors.Is(wrapped, ErrInvalidID) {
		t.Fatalf("errors.Is(wrapped, ErrInvalidID) = false")
	}
	if !errors.Is(wrapped, cause) {
		t.Fatalf("errors.Is(wrapped, cause) = false")
	}

	plain := errors.New("plain failure")
	fromPlain := Wrap(plain, cause)
	if fromPlain.Code != CodeUnknown {
		t.Fatalf("Code = %q, want %q", fromPlain.Code, CodeUnknown)
	}
	if fromPlain.Message != plain.Error() {
		t.Fatalf("Message = %q, want %q", fromPlain.Message, plain.Error())
	}
	if fromPlain.Cause != cause {
		t.Fatalf("Cause = %v, want %v", fromPlain.Cause, cause)
	}
}

func TestWithMessage(t *testing.T) {
	cause := errors.New("root cause")
	base := New(CodeUnsupportedSize, "old message", cause)

	updated := WithMessage(base, "new message")
	if updated.Code != base.Code {
		t.Fatalf("Code = %q, want %q", updated.Code, base.Code)
	}
	if updated.Message != "new message" {
		t.Fatalf("Message = %q, want %q", updated.Message, "new message")
	}
	if updated.Cause != cause {
		t.Fatalf("Cause = %v, want %v", updated.Cause, cause)
	}
	if base.Message != "old message" {
		t.Fatalf("base Message changed to %q", base.Message)
	}

	fromPlain := WithMessage(errors.New("plain"), "wrapped plain")
	if fromPlain.Code != CodeUnknown {
		t.Fatalf("Code = %q, want %q", fromPlain.Code, CodeUnknown)
	}
	if fromPlain.Message != "wrapped plain" {
		t.Fatalf("Message = %q, want %q", fromPlain.Message, "wrapped plain")
	}
	if fromPlain.Cause != nil {
		t.Fatalf("Cause = %v, want nil", fromPlain.Cause)
	}
}

func TestSentinelErrors(t *testing.T) {
	tests := []struct {
		err     *Error
		code    Code
		message string
	}{
		{ErrInvalidID, CodeInvalidID, "invalid id"},
		{ErrInvalidUUID, CodeInvalidUUID, "invalid uuid"},
		{ErrInvalidUUIDVersion, CodeInvalidUUIDVersion, "invalid uuid version"},
		{ErrInvalidUUIDVariant, CodeInvalidUUIDVariant, "invalid uuid variant"},
		{ErrInvalidConfig, CodeInvalidConfig, "invalid generator configuration"},
		{ErrUnsupportedSize, CodeUnsupportedSize, "unsupported size"},
		{ErrUnsupportedEncoding, CodeUnsupportedEncoding, "unsupported encoding"},
		{ErrRandomReadFailed, CodeRandomReadFailed, "failed to read random bytes"},
		{ErrEmptyID, CodeEmptyID, "cannot use empty id"},
	}

	for _, tt := range tests {
		if tt.err.Code != tt.code {
			t.Errorf("code = %q, want %q", tt.err.Code, tt.code)
		}
		if tt.err.Message != tt.message {
			t.Errorf("message = %q, want %q", tt.err.Message, tt.message)
		}
		if tt.err.Cause != nil {
			t.Errorf("cause = %v, want nil", tt.err.Cause)
		}
		if !errors.Is(tt.err, tt.err) {
			t.Errorf("errors.Is(%v, itself) = false", tt.err)
		}
	}
}
