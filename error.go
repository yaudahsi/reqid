package reqid

import "github.com/yaudahsi/reqid/internal/reqiderr"

// Error is a coded error returned by reqid generators. It supports errors.Is
// and errors.As through its Code and Unwrap methods.
type Error = reqiderr.Error

// ErrorCode identifies the kind of error returned by reqid.
type ErrorCode = reqiderr.Code

const (
	// CodeInvalidID reports an ID that does not match the generator format.
	CodeInvalidID ErrorCode = reqiderr.CodeInvalidID
	// CodeInvalidUUID reports a string that is not a valid UUID.
	CodeInvalidUUID ErrorCode = reqiderr.CodeInvalidUUID
	// CodeInvalidUUIDVersion reports a UUID with a version other than 7.
	CodeInvalidUUIDVersion ErrorCode = reqiderr.CodeInvalidUUIDVersion
	// CodeInvalidUUIDVariant reports a UUID with a variant other than RFC 4122.
	CodeInvalidUUIDVariant ErrorCode = reqiderr.CodeInvalidUUIDVariant
	// CodeInvalidConfig reports an unusable generator configuration.
	CodeInvalidConfig ErrorCode = reqiderr.CodeInvalidConfig
	// CodeUnsupportedSize reports an unsupported byte size.
	CodeUnsupportedSize ErrorCode = reqiderr.CodeUnsupportedSize
	// CodeUnsupportedEncoding reports an unsupported output encoding.
	CodeUnsupportedEncoding ErrorCode = reqiderr.CodeUnsupportedEncoding
	// CodeRandomReadFailed reports a failure while reading crypto/rand.
	CodeRandomReadFailed ErrorCode = reqiderr.CodeRandomReadFailed
	// CodeEmptyID reports an attempt to store an empty ID in a context.
	CodeEmptyID ErrorCode = reqiderr.CodeEmptyID
	// CodeUnknown wraps an error that is not a reqid error.
	CodeUnknown ErrorCode = reqiderr.CodeUnknown
)

// Sentinel errors for use with errors.Is.
var (
	ErrInvalidID           = reqiderr.ErrInvalidID
	ErrInvalidUUID         = reqiderr.ErrInvalidUUID
	ErrInvalidUUIDVersion  = reqiderr.ErrInvalidUUIDVersion
	ErrInvalidUUIDVariant  = reqiderr.ErrInvalidUUIDVariant
	ErrInvalidConfig       = reqiderr.ErrInvalidConfig
	ErrUnsupportedSize     = reqiderr.ErrUnsupportedSize
	ErrUnsupportedEncoding = reqiderr.ErrUnsupportedEncoding
	ErrRandomReadFailed    = reqiderr.ErrRandomReadFailed
	ErrEmptyID             = reqiderr.ErrEmptyID
)
