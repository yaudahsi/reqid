package random

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/yaudahsi/reqid/internal/ctxid"
	"github.com/yaudahsi/reqid/internal/reqiderr"
)

func TestNewGeneratorDefaults(t *testing.T) {
	gen, err := NewGenerator()
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	if gen.size != int(Bytes16) {
		t.Fatalf("size = %d, want %d", gen.size, Bytes16)
	}
	if gen.encode != UrlEnc {
		t.Fatalf("encode = %v, want %v", gen.encode, UrlEnc)
	}

	id, err := gen.GenerateID()
	if err != nil {
		t.Fatalf("GenerateID: %v", err)
	}
	if len(id) != 22 {
		t.Fatalf("len(id) = %d, want 22", len(id))
	}
	if err := gen.ValidateID(id); err != nil {
		t.Fatalf("ValidateID(%q): %v", id, err)
	}
}

func TestGeneratorOptions(t *testing.T) {
	tests := []struct {
		name     string
		opts     []Options
		wantSize int
		wantEnc  Encoding
		wantLen  int
	}{
		{
			name:     "nil option ignored",
			opts:     []Options{nil},
			wantSize: int(Bytes16),
			wantEnc:  UrlEnc,
			wantLen:  22,
		},
		{
			name:     "size16",
			opts:     []Options{WithSize(Bytes16)},
			wantSize: int(Bytes16),
			wantEnc:  UrlEnc,
			wantLen:  22,
		},
		{
			name:     "size24 url",
			opts:     []Options{WithSize(Bytes24)},
			wantSize: int(Bytes24),
			wantEnc:  UrlEnc,
			wantLen:  32,
		},
		{
			name:     "size32 hex",
			opts:     []Options{WithSize(Bytes32), WithEncoding(HexEnc)},
			wantSize: int(Bytes32),
			wantEnc:  HexEnc,
			wantLen:  64,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen, err := NewGenerator(tt.opts...)
			if err != nil {
				t.Fatalf("NewGenerator: %v", err)
			}
			if gen.size != tt.wantSize {
				t.Fatalf("size = %d, want %d", gen.size, tt.wantSize)
			}
			if gen.encode != tt.wantEnc {
				t.Fatalf("encode = %v, want %v", gen.encode, tt.wantEnc)
			}
			id, err := gen.GenerateID()
			if err != nil {
				t.Fatalf("GenerateID: %v", err)
			}
			if len(id) != tt.wantLen {
				t.Fatalf("len(id) = %d, want %d (id=%q)", len(id), tt.wantLen, id)
			}
			if err := gen.ValidateID(id); err != nil {
				t.Fatalf("ValidateID(%q): %v", id, err)
			}
		})
	}
}

func TestNewGeneratorInvalidOptions(t *testing.T) {
	tests := []struct {
		name     string
		opts     []Options
		sentinel error
		code     reqiderr.Code
	}{
		{
			name:     "zero size",
			opts:     []Options{WithSize(Size(0))},
			sentinel: reqiderr.ErrUnsupportedSize,
			code:     reqiderr.CodeUnsupportedSize,
		},
		{
			name:     "unsupported size",
			opts:     []Options{WithSize(Size(999))},
			sentinel: reqiderr.ErrUnsupportedSize,
			code:     reqiderr.CodeUnsupportedSize,
		},
		{
			name:     "zero encoding",
			opts:     []Options{WithEncoding(Encoding(0))},
			sentinel: reqiderr.ErrUnsupportedEncoding,
			code:     reqiderr.CodeUnsupportedEncoding,
		},
		{
			name:     "unsupported encoding",
			opts:     []Options{WithEncoding(Encoding(999))},
			sentinel: reqiderr.ErrUnsupportedEncoding,
			code:     reqiderr.CodeUnsupportedEncoding,
		},
		{
			name:     "unsupported size and encoding",
			opts:     []Options{WithSize(Size(999)), WithEncoding(Encoding(999))},
			sentinel: reqiderr.ErrUnsupportedEncoding,
			code:     reqiderr.CodeUnsupportedEncoding,
		},
		{
			name:     "invalid option overrides valid option",
			opts:     []Options{WithSize(Bytes32), WithEncoding(HexEnc), WithSize(Size(0))},
			sentinel: reqiderr.ErrUnsupportedSize,
			code:     reqiderr.CodeUnsupportedSize,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen, err := NewGenerator(tt.opts...)
			if gen != nil {
				t.Fatalf("NewGenerator returned %#v, want nil on invalid config", gen)
			}
			requireCoded(t, err, tt.sentinel, tt.code)
		})
	}
}

func TestGenerateIDBadConfig(t *testing.T) {
	tests := []struct {
		name     string
		gen      *generatorRandom
		sentinel error
		code     reqiderr.Code
	}{
		{
			name:     "nil receiver",
			gen:      nil,
			sentinel: reqiderr.ErrInvalidConfig,
			code:     reqiderr.CodeInvalidConfig,
		},
		{
			name:     "zero size",
			gen:      &generatorRandom{size: 0, encode: UrlEnc},
			sentinel: reqiderr.ErrUnsupportedSize,
			code:     reqiderr.CodeUnsupportedSize,
		},
		{
			name:     "unsupported size",
			gen:      &generatorRandom{size: 99, encode: UrlEnc},
			sentinel: reqiderr.ErrUnsupportedSize,
			code:     reqiderr.CodeUnsupportedSize,
		},
		{
			name:     "unsupported encoding",
			gen:      &generatorRandom{size: int(Bytes16), encode: Encoding(0)},
			sentinel: reqiderr.ErrUnsupportedEncoding,
			code:     reqiderr.CodeUnsupportedEncoding,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := tt.gen.GenerateID()
			if id != "" {
				t.Fatalf("GenerateID returned %q on error", id)
			}
			requireCoded(t, err, tt.sentinel, tt.code)
		})
	}
}

func TestValidateIDBadCases(t *testing.T) {
	tests := []struct {
		name     string
		gen      *generatorRandom
		id       string
		sentinel error
		code     reqiderr.Code
		hasCause bool
	}{
		{
			name:     "nil receiver",
			gen:      nil,
			id:       "anything",
			sentinel: reqiderr.ErrInvalidConfig,
			code:     reqiderr.CodeInvalidConfig,
		},
		{
			name:     "zero size config",
			gen:      &generatorRandom{},
			id:       "anything",
			sentinel: reqiderr.ErrInvalidConfig,
			code:     reqiderr.CodeInvalidConfig,
		},
		{
			name:     "unsupported encoding config",
			gen:      &generatorRandom{size: int(Bytes16), encode: Encoding(0)},
			id:       "anything",
			sentinel: reqiderr.ErrUnsupportedEncoding,
			code:     reqiderr.CodeUnsupportedEncoding,
		},
		{
			name:     "hex short",
			gen:      &generatorRandom{size: int(Bytes16), encode: HexEnc},
			id:       strings.Repeat("a", 31),
			sentinel: reqiderr.ErrInvalidID,
			code:     reqiderr.CodeInvalidID,
		},
		{
			name:     "hex invalid character",
			gen:      &generatorRandom{size: int(Bytes16), encode: HexEnc},
			id:       strings.Repeat("g", 32),
			sentinel: reqiderr.ErrInvalidID,
			code:     reqiderr.CodeInvalidID,
			hasCause: true,
		},
		{
			name:     "url short",
			gen:      &generatorRandom{size: int(Bytes16), encode: UrlEnc},
			id:       strings.Repeat("a", 21),
			sentinel: reqiderr.ErrInvalidID,
			code:     reqiderr.CodeInvalidID,
		},
		{
			name:     "url invalid character",
			gen:      &generatorRandom{size: int(Bytes16), encode: UrlEnc},
			id:       strings.Repeat("!", 22),
			sentinel: reqiderr.ErrInvalidID,
			code:     reqiderr.CodeInvalidID,
			hasCause: true,
		},
		{
			name:     "hex uppercase",
			gen:      &generatorRandom{size: int(Bytes16), encode: HexEnc},
			id:       strings.Repeat("A", 32),
			sentinel: reqiderr.ErrInvalidID,
			code:     reqiderr.CodeInvalidID,
		},
		{
			name:     "url non-canonical trailing bits",
			gen:      &generatorRandom{size: int(Bytes16), encode: UrlEnc},
			id:       strings.Repeat("A", 21) + "B",
			sentinel: reqiderr.ErrInvalidID,
			code:     reqiderr.CodeInvalidID,
			hasCause: true,
		},
		{
			name:     "url padded",
			gen:      &generatorRandom{size: int(Bytes16), encode: UrlEnc},
			id:       strings.Repeat("a", 22) + "=",
			sentinel: reqiderr.ErrInvalidID,
			code:     reqiderr.CodeInvalidID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.gen.ValidateID(tt.id)
			coded := requireCoded(t, err, tt.sentinel, tt.code)
			if tt.hasCause && coded.Cause == nil {
				t.Fatal("Error.Cause is nil, want decode error")
			}
			if !tt.hasCause && coded.Cause != nil {
				t.Fatalf("Error.Cause = %v, want nil", coded.Cause)
			}
		})
	}
}

func TestValidateIDRejectsNonCanonicalEncodings(t *testing.T) {
	gen := &generatorRandom{size: int(Bytes16), encode: HexEnc}
	id, err := gen.GenerateID()
	if err != nil {
		t.Fatalf("GenerateID: %v", err)
	}
	if id != strings.ToLower(id) {
		t.Fatalf("id = %q, want lowercase hex", id)
	}
	err = gen.ValidateID(strings.ToUpper(id))
	if !errors.Is(err, reqiderr.ErrInvalidID) {
		t.Fatalf("ValidateID(uppercase) = %v, want ErrInvalidID", err)
	}
	requireCoded(t, err, reqiderr.ErrInvalidID, reqiderr.CodeInvalidID)

	urlGen := &generatorRandom{size: int(Bytes16), encode: UrlEnc}
	err = urlGen.ValidateID(strings.Repeat("A", 21) + "B")
	if !errors.Is(err, reqiderr.ErrInvalidID) {
		t.Fatalf("ValidateID(non-canonical) = %v, want ErrInvalidID", err)
	}
	requireCoded(t, err, reqiderr.ErrInvalidID, reqiderr.CodeInvalidID)
}

func TestRandomInjectAndReplace(t *testing.T) {
	gen, err := NewGenerator()
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}

	ctx, err := gen.InjectID(context.Background())
	if err != nil {
		t.Fatalf("InjectID: %v", err)
	}
	id, ok := ctxid.FromCtx(ctx)
	if !ok || id == "" {
		t.Fatalf("FromCtx = (%q, %v), want generated ID", id, ok)
	}
	if err := gen.ValidateID(id); err != nil {
		t.Fatalf("ValidateID(%q): %v", id, err)
	}

	existing, err := ctxid.WithCtx(context.Background(), "keep-me")
	if err != nil {
		t.Fatalf("WithCtx: %v", err)
	}
	kept, err := gen.InjectID(existing)
	if err != nil {
		t.Fatalf("InjectID(existing): %v", err)
	}
	if kept != existing {
		t.Fatal("InjectID replaced the context for an existing ID")
	}

	replaced, err := gen.ReplaceID(existing)
	if err != nil {
		t.Fatalf("ReplaceID: %v", err)
	}
	newID, ok := ctxid.FromCtx(replaced)
	if !ok || newID == "" || newID == "keep-me" {
		t.Fatalf("FromCtx(replaced) = (%q, %v), want new ID", newID, ok)
	}
	if err := gen.ValidateID(newID); err != nil {
		t.Fatalf("ValidateID(%q): %v", newID, err)
	}
}

func requireCoded(t *testing.T, err error, sentinel error, code reqiderr.Code) *reqiderr.Error {
	t.Helper()
	if !errors.Is(err, sentinel) {
		t.Fatalf("errors.Is(%v, %v) = false", err, sentinel)
	}
	var coded *reqiderr.Error
	if !errors.As(err, &coded) {
		t.Fatalf("errors.As(%T, *reqiderr.Error) = false", err)
	}
	if coded.Code != code {
		t.Fatalf("code = %q, want %q", coded.Code, code)
	}
	return coded
}
