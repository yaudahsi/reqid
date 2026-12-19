package reqiderr

import "fmt"

// Code identifies an error category.
type Code string

const (
	CodeInvalidID           Code = "REQID_INVALID_ID"
	CodeInvalidUUID         Code = "REQID_INVALID_UUID"
	CodeInvalidUUIDVersion  Code = "REQID_INVALID_UUID_VERSION"
	CodeInvalidUUIDVariant  Code = "REQID_INVALID_UUID_VARIANT"
	CodeInvalidConfig       Code = "REQID_INVALID_CONFIG"
	CodeUnsupportedSize     Code = "REQID_UNSUPPORTED_SIZE"
	CodeUnsupportedEncoding Code = "REQID_UNSUPPORTED_ENCODING"
	CodeRandomReadFailed    Code = "REQID_RANDOM_READ_FAILED"
	CodeUnknown             Code = "REQID_UNKNOWN"
	CodeEmptyID             Code = "REQID_EMPTY_ID"
)

// Error is a coded error with an optional cause.
type Error struct {
	Code    Code
	Message string
	Cause   error
}

// Error formats the code, message, and cause.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying cause, if any.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// Is reports whether target is an *Error with the same Code.
func (e *Error) Is(target error) bool {
	if e == nil {
		return false
	}
	t, ok := target.(*Error)
	return ok && e.Code == t.Code
}

// New returns an *Error with the given code, message, and cause.
func New(code Code, message string, cause error) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

// Wrap preserves the base error's code and attaches cause.
func Wrap(base error, cause error) *Error {
	if e, ok := base.(*Error); ok {
		return &Error{
			Code:    e.Code,
			Message: e.Message,
			Cause:   cause,
		}
	}
	return &Error{
		Code:    CodeUnknown,
		Message: base.Error(),
		Cause:   cause,
	}
}

// WithMessage preserves the base error's code and cause with a new message.
func WithMessage(base error, message string) *Error {
	if e, ok := base.(*Error); ok {
		return &Error{
			Code:    e.Code,
			Message: message,
			Cause:   e.Cause,
		}
	}
	return &Error{
		Code:    CodeUnknown,
		Message: message,
	}
}

// Sentinel errors matched by Code through errors.Is.
var (
	ErrInvalidID           = New(CodeInvalidID, "invalid id", nil)
	ErrInvalidUUID         = New(CodeInvalidUUID, "invalid uuid", nil)
	ErrInvalidUUIDVersion  = New(CodeInvalidUUIDVersion, "invalid uuid version", nil)
	ErrInvalidUUIDVariant  = New(CodeInvalidUUIDVariant, "invalid uuid variant", nil)
	ErrInvalidConfig       = New(CodeInvalidConfig, "invalid generator configuration", nil)
	ErrUnsupportedSize     = New(CodeUnsupportedSize, "unsupported size", nil)
	ErrUnsupportedEncoding = New(CodeUnsupportedEncoding, "unsupported encoding", nil)
	ErrRandomReadFailed    = New(CodeRandomReadFailed, "failed to read random bytes", nil)
	ErrEmptyID             = New(CodeEmptyID, "cannot use empty id", nil)
)
