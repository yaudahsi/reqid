package reqid

import "github.com/yaudahsi/reqid/internal/reqiderr"

// Error is a coded error returned by reqid generators.
type Error = reqiderr.Error

type ErrorCode = reqiderr.Code

const (
	CodeInvalidID           ErrorCode = reqiderr.CodeInvalidID
	CodeInvalidUUID         ErrorCode = reqiderr.CodeInvalidUUID
	CodeInvalidUUIDVersion  ErrorCode = reqiderr.CodeInvalidUUIDVersion
	CodeInvalidUUIDVariant  ErrorCode = reqiderr.CodeInvalidUUIDVariant
	CodeInvalidConfig       ErrorCode = reqiderr.CodeInvalidConfig
	CodeUnsupportedSize     ErrorCode = reqiderr.CodeUnsupportedSize
	CodeUnsupportedEncoding ErrorCode = reqiderr.CodeUnsupportedEncoding
	CodeRandomReadFailed    ErrorCode = reqiderr.CodeRandomReadFailed
	CodeUnknown             ErrorCode = reqiderr.CodeUnknown
)

var (
	ErrInvalidID           = reqiderr.ErrInvalidID
	ErrInvalidUUID         = reqiderr.ErrInvalidUUID
	ErrInvalidUUIDVersion  = reqiderr.ErrInvalidUUIDVersion
	ErrInvalidUUIDVariant  = reqiderr.ErrInvalidUUIDVariant
	ErrInvalidConfig       = reqiderr.ErrInvalidConfig
	ErrUnsupportedSize     = reqiderr.ErrUnsupportedSize
	ErrUnsupportedEncoding = reqiderr.ErrUnsupportedEncoding
	ErrRandomReadFailed    = reqiderr.ErrRandomReadFailed
)
