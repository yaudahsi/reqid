package reqid

import (
	"context"

	"github.com/yaudahsi/reqid/internal/ctxid"
	"github.com/yaudahsi/reqid/internal/random"
	"github.com/yaudahsi/reqid/internal/uuidv7"
)

// Generator creates, validates, and stores request IDs in contexts. Request IDs
// are for observability, logging, and request tracing only; they are not
// security tokens and must not be used for authentication or authorization.
type Generator interface {
	// GenerateID returns a new request ID for logging, tracing, and correlation.
	GenerateID() (string, error)
	// ValidateID reports whether id is in the canonical format produced by
	// this generator. It validates the format only, not the origin or
	// authenticity of the ID.
	ValidateID(id string) error
	// InjectID stores a generated ID in ctx unless ctx already carries one.
	// An existing ID is kept as-is without validation or authenticity checks.
	InjectID(ctx context.Context) (context.Context, error)
	// ReplaceID stores a newly generated ID in ctx, overwriting any existing ID.
	ReplaceID(ctx context.Context) (context.Context, error)
}

// WithCtx returns a context carrying the given ID. It returns ErrEmptyID when
// id is empty, together with the original context unchanged. A nil ctx is
// replaced with context.Background().
func WithCtx(ctx context.Context, id string) (context.Context, error) {
	return ctxid.WithCtx(ctx, id)
}

// FromCtx reports the ID stored in ctx, if any. A nil ctx reports no ID.
func FromCtx(ctx context.Context) (string, bool) {
	return ctxid.FromCtx(ctx)
}

// Encoding selects how random bytes are encoded into a string ID.
type Encoding = random.Encoding

const (
	// EncodingBase64URL encodes IDs with unpadded base64url.
	EncodingBase64URL = random.UrlEnc
	// EncodingHex encodes IDs as lowercase hexadecimal.
	EncodingHex = random.HexEnc
)

// Size is the number of random bytes used to build an ID.
type Size = random.Size

const (
	// Size16 uses 16 random bytes.
	Size16 = random.Bytes16
	// Size24 uses 24 random bytes.
	Size24 = random.Bytes24
	// Size32 uses 32 random bytes.
	Size32 = random.Bytes32
)

// RandomOption configures a generator returned by NewRandom.
type RandomOption = random.Options

// WithEncoding sets the output encoding for NewRandom. Unsupported values make
// NewRandom return ErrUnsupportedEncoding.
func WithEncoding(encode Encoding) RandomOption {
	return random.WithEncoding(encode)
}

// WithSize sets the number of random bytes for NewRandom. Unsupported values
// make NewRandom return ErrUnsupportedSize.
func WithSize(size Size) RandomOption {
	return random.WithSize(size)
}

// New returns the default generator, backed by uuidv7.
func New() Generator {
	return uuidv7.GeneratorUUIDV7{}
}

// NewUUIDv7 returns a generator backed by uuidv7.
func NewUUIDv7() Generator {
	return uuidv7.GeneratorUUIDV7{}
}

// NewRandom returns a generator backed by crypto/rand, or an error when the
// options contain an unsupported size or encoding.
func NewRandom(opts ...RandomOption) (Generator, error) {
	gen, err := random.NewGenerator(opts...)
	if err != nil {
		return nil, err
	}
	return gen, nil
}
