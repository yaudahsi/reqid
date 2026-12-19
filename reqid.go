package reqid

import (
	"context"

	"github.com/yaudahsi/reqid/internal/ctxid"
	"github.com/yaudahsi/reqid/internal/random"
	"github.com/yaudahsi/reqid/internal/uuidv7"
)

// Key is the context key under which the request ID is stored.
var Key = ctxid.Key

type Generator interface {
	GenerateID() (string, error)
	ValidateID(id string) error
	InjectID(ctx context.Context) (context.Context, error)
	ReplaceID(ctx context.Context) (context.Context, error)
}

// WithCtx returns a context carrying the given ID.
func WithCtx(ctx context.Context, id string) context.Context {
	return ctxid.WithCtx(ctx, id)
}

// FromCtx reports the ID stored in ctx, if any.
func FromCtx(ctx context.Context) (string, bool) {
	return ctxid.FromCtx(ctx)
}

type Encoding = random.Encoding

const (
	EncodingBase64URL = random.UrlEnc
	EncodingHex       = random.HexEnc
)

type Size = random.Size

const (
	Size16 = random.Bytes16
	Size24 = random.Bytes24
	Size32 = random.Bytes32
)

type RandomOption = random.Options

func WithEncoding(encode Encoding) RandomOption {
	return random.WithEncoding(encode)
}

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

// NewRandom returns a generator backed by crypto/rand.
func NewRandom(opts ...RandomOption) Generator {
	return random.NewGenerator(opts...)
}
