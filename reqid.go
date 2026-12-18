package reqid

import (
	"github.com/yaudahsi/reqid/internal/random"
	"github.com/yaudahsi/reqid/internal/uuidv7"
)

type Generator interface {
	GenerateID() (string, error)
	ValidateID(id string) error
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
