package random

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
)

type Encoding uint

const (
	HexEnc Encoding = iota + 1
	UrlEnc
)

type Size uint

const (
	Bytes16 Size = 16
	Bytes24 Size = 24
	Bytes32 Size = 32
)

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
			gr.size = int(Bytes32)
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
		return "", errors.New("size unsupported")
	}

	if _, err := rand.Read(buff); err != nil {
		return "", err
	}

	switch g.encode {
	case HexEnc:
		return hex.EncodeToString(buff), nil
	case UrlEnc:
		return base64.RawURLEncoding.EncodeToString(buff), nil
	default:
		return "", errors.New("encoding unsupported")
	}
}

func (g *generatorRandom) ValidateID(id string) error {
	if g == nil || g.size <= 0 {
		return errors.New("invalid generator configuration")
	}
	if err := g.validateConf(); err != nil {
		return err
	}
	switch g.encode {
	case HexEnc:
		if len(id) != g.size*2 {
			return errors.New("invalid id")
		}
		decoded, err := hex.DecodeString(id)
		if err != nil || len(decoded) != g.size {
			return errors.New("invalid id")
		}
	case UrlEnc:
		if len(id) != base64.RawURLEncoding.EncodedLen(g.size) {
			return errors.New("invalid id")
		}
		decoded, err := base64.RawURLEncoding.DecodeString(id)
		if err != nil || len(decoded) != g.size {
			return errors.New("invalid id")
		}
	default:
		return errors.New("invalid generator configuration")
	}
	return nil
}

func (g *generatorRandom) validateConf() error {
	if g == nil {
		return errors.New("invalid generator configuration")
	}
	sizeSupported := []Size{Bytes16, Bytes24, Bytes32}
	if !slices.Contains(sizeSupported, Size(g.size)) {
		return fmt.Errorf("error: bytes size %v unsupported", g.size)
	}
	encSupported := []Encoding{UrlEnc, HexEnc}
	if !slices.Contains(encSupported, g.encode) {
		return fmt.Errorf("error: encoding %v unsupported", g.encode)
	}
	return nil
}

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
