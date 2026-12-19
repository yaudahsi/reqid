package random

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"slices"

	"github.com/yaudahsi/reqid/internal/ctxid"
	"github.com/yaudahsi/reqid/internal/reqiderr"
)

// Encoding selects how random bytes are converted to a string.
type Encoding uint

const (
	// HexEnc encodes IDs as lowercase hexadecimal.
	HexEnc Encoding = iota + 1
	// UrlEnc encodes IDs with unpadded base64url.
	UrlEnc
)

// Size is the number of random bytes in an ID.
type Size uint

const (
	// Bytes16 uses 16 random bytes.
	Bytes16 Size = 16
	// Bytes24 uses 24 random bytes.
	Bytes24 Size = 24
	// Bytes32 uses 32 random bytes.
	Bytes32 Size = 32
)

// Options configures a random generator.
type Options func(*generatorRandom)

// WithEncoding sets the output encoding. Supported values are HexEnc and UrlEnc.
func WithEncoding(encode Encoding) Options {
	return func(gr *generatorRandom) {
		supportedEnc := []Encoding{HexEnc, UrlEnc}
		if !slices.Contains(supportedEnc, encode) {
			gr.encode = UrlEnc
			return
		}
		gr.encode = encode
	}
}

// WithSize sets the raw ID size in bytes. Supported values are Bytes16, Bytes24, and Bytes32.
func WithSize(size Size) Options {
	return func(gr *generatorRandom) {
		supportedSize := []Size{Bytes16, Bytes24, Bytes32}
		if !slices.Contains(supportedSize, size) {
			gr.size = int(Bytes16)
			return
		}
		gr.size = int(size)
	}
}

type generatorRandom struct {
	size   int
	encode Encoding
}

func (g *generatorRandom) GenerateID() (string, error) {
	if err := g.validateConf(); err != nil {
		return "", err
	}

	var buff []byte
	switch Size(g.size) {
	case Bytes16:
		var raw [16]byte
		buff = raw[:]
	case Bytes24:
		var raw [24]byte
		buff = raw[:]
	case Bytes32:
		var raw [32]byte
		buff = raw[:]
	default:
		return "", reqiderr.WithMessage(reqiderr.ErrUnsupportedSize, fmt.Sprintf("bytes size %v unsupported", g.size))
	}

	if _, err := rand.Read(buff); err != nil {
		return "", reqiderr.Wrap(reqiderr.ErrRandomReadFailed, err)
	}

	switch g.encode {
	case HexEnc:
		return hex.EncodeToString(buff), nil
	case UrlEnc:
		return base64.RawURLEncoding.EncodeToString(buff), nil
	default:
		return "", reqiderr.WithMessage(reqiderr.ErrUnsupportedEncoding, fmt.Sprintf("encoding %v unsupported", g.encode))
	}
}

func (g *generatorRandom) InjectID(ctx context.Context) (context.Context, error) {
	return ctxid.Inject(ctx, g)
}

func (g *generatorRandom) ReplaceID(ctx context.Context) (context.Context, error) {
	return ctxid.Replace(ctx, g)
}

// ValidateID reports whether id is the canonical encoding produced by g. It
// validates the format only, not the origin or authenticity of the ID.
func (g *generatorRandom) ValidateID(id string) error {
	if g == nil || g.size <= 0 {
		return reqiderr.ErrInvalidConfig
	}
	if err := g.validateConf(); err != nil {
		return err
	}
	switch g.encode {
	case HexEnc:
		if len(id) != g.size*2 {
			return reqiderr.ErrInvalidID
		}
		decoded, err := hex.DecodeString(id)
		if err != nil {
			return reqiderr.Wrap(reqiderr.ErrInvalidID, err)
		}
		if len(decoded) != g.size || hex.EncodeToString(decoded) != id {
			return reqiderr.ErrInvalidID
		}
	case UrlEnc:
		if len(id) != base64.RawURLEncoding.EncodedLen(g.size) {
			return reqiderr.ErrInvalidID
		}
		decoded, err := base64.RawURLEncoding.Strict().DecodeString(id)
		if err != nil {
			return reqiderr.Wrap(reqiderr.ErrInvalidID, err)
		}
		if len(decoded) != g.size || base64.RawURLEncoding.EncodeToString(decoded) != id {
			return reqiderr.ErrInvalidID
		}
	default:
		return reqiderr.WithMessage(reqiderr.ErrUnsupportedEncoding, fmt.Sprintf("encoding %v unsupported", g.encode))
	}
	return nil
}

func (g *generatorRandom) validateConf() error {
	if g == nil {
		return reqiderr.ErrInvalidConfig
	}
	sizeSupported := []Size{Bytes16, Bytes24, Bytes32}
	if !slices.Contains(sizeSupported, Size(g.size)) {
		return reqiderr.WithMessage(reqiderr.ErrUnsupportedSize, fmt.Sprintf("bytes size %v unsupported", g.size))
	}
	encSupported := []Encoding{UrlEnc, HexEnc}
	if !slices.Contains(encSupported, g.encode) {
		return reqiderr.WithMessage(reqiderr.ErrUnsupportedEncoding, fmt.Sprintf("encoding %v unsupported", g.encode))
	}
	return nil
}

// NewGenerator returns a crypto/rand-backed generator. Defaults are 16 bytes
// encoded with unpadded base64url.
func NewGenerator(option ...Options) *generatorRandom {
	gen := &generatorRandom{
		size:   int(Bytes16),
		encode: UrlEnc,
	}
	for _, opt := range option {
		if opt != nil {
			opt(gen)
		}
	}
	return gen
}
