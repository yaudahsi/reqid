package uuidv7

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/yaudahsi/reqid/internal/ctxid"
	"github.com/yaudahsi/reqid/internal/reqiderr"
)

func TestGenerateIDAndValidateID(t *testing.T) {
	gen := GeneratorUUIDV7{}

	first, err := gen.GenerateID()
	if err != nil {
		t.Fatalf("GenerateID: %v", err)
	}
	if first == "" {
		t.Fatal("GenerateID returned an empty ID")
	}
	if err := gen.ValidateID(first); err != nil {
		t.Fatalf("ValidateID(%q): %v", first, err)
	}

	second, err := gen.GenerateID()
	if err != nil {
		t.Fatalf("GenerateID: %v", err)
	}
	if second == first {
		t.Fatalf("GenerateID returned duplicate ID %q", first)
	}
	if err := gen.ValidateID(second); err != nil {
		t.Fatalf("ValidateID(%q): %v", second, err)
	}
}

func TestValidateIDBadCases(t *testing.T) {
	gen := GeneratorUUIDV7{}

	badVariant := uuid.NewV7()
	badVariant[8] = 0x00
	valid := uuid.NewV7().String()

	tests := []struct {
		name     string
		id       string
		sentinel error
		code     reqiderr.Code
	}{
		{
			name:     "empty",
			id:       "",
			sentinel: reqiderr.ErrInvalidUUID,
			code:     reqiderr.CodeInvalidUUID,
		},
		{
			name:     "malformed",
			id:       "not-a-uuid",
			sentinel: reqiderr.ErrInvalidUUID,
			code:     reqiderr.CodeInvalidUUID,
		},
		{
			name:     "uppercase",
			id:       strings.ToUpper(valid),
			sentinel: reqiderr.ErrInvalidUUID,
			code:     reqiderr.CodeInvalidUUID,
		},
		{
			name:     "no hyphens",
			id:       strings.ReplaceAll(valid, "-", ""),
			sentinel: reqiderr.ErrInvalidUUID,
			code:     reqiderr.CodeInvalidUUID,
		},
		{
			name:     "braced",
			id:       "{" + valid + "}",
			sentinel: reqiderr.ErrInvalidUUID,
			code:     reqiderr.CodeInvalidUUID,
		},
		{
			name:     "urn",
			id:       "urn:uuid:" + valid,
			sentinel: reqiderr.ErrInvalidUUID,
			code:     reqiderr.CodeInvalidUUID,
		},
		{
			name:     "version 4",
			id:       uuid.NewV4().String(),
			sentinel: reqiderr.ErrInvalidUUIDVersion,
			code:     reqiderr.CodeInvalidUUIDVersion,
		},
		{
			name:     "invalid variant",
			id:       badVariant.String(),
			sentinel: reqiderr.ErrInvalidUUIDVariant,
			code:     reqiderr.CodeInvalidUUIDVariant,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := gen.ValidateID(tt.id)
			if !errors.Is(err, tt.sentinel) {
				t.Fatalf("ValidateID(%q) = %v, want %v", tt.id, err, tt.sentinel)
			}
			var coded *reqiderr.Error
			if !errors.As(err, &coded) {
				t.Fatalf("errors.As(%T, *reqiderr.Error) = false", err)
			}
			if coded.Code != tt.code {
				t.Fatalf("code = %q, want %q", coded.Code, tt.code)
			}
		})
	}
}

func TestV7Time(t *testing.T) {
	gen := GeneratorUUIDV7{}
	id, err := gen.GenerateID()
	if err != nil {
		t.Fatalf("GenerateID: %v", err)
	}
	u, err := uuid.Parse(id)
	if err != nil {
		t.Fatalf("uuid.Parse(%q): %v", id, err)
	}

	got, ok := V7Time(u)
	if !ok {
		t.Fatal("V7Time(valid) = false, want true")
	}
	if got.Location() != time.UTC {
		t.Fatalf("V7Time location = %v, want UTC", got.Location())
	}
	if delta := time.Since(got); delta < 0 || delta > time.Minute {
		t.Fatalf("V7Time = %v, want a recent time", got)
	}

	ms := int64(1700000000123)
	u[0] = byte(ms >> 40)
	u[1] = byte(ms >> 32)
	u[2] = byte(ms >> 24)
	u[3] = byte(ms >> 16)
	u[4] = byte(ms >> 8)
	u[5] = byte(ms)
	u[6] = (u[6] & 0x0f) | (7 << 4)
	u[8] = (u[8] & 0x3f) | 0x80

	got, ok = V7Time(u)
	if !ok {
		t.Fatal("V7Time(constructed) = false, want true")
	}
	want := time.UnixMilli(ms).UTC()
	if !got.Equal(want) {
		t.Fatalf("V7Time = %v, want %v", got, want)
	}

	if _, ok := V7Time(uuid.NewV4()); ok {
		t.Fatal("V7Time(v4) = true, want false")
	}
	badVariant := uuid.NewV7()
	badVariant[8] = 0x00
	if _, ok := V7Time(badVariant); ok {
		t.Fatal("V7Time(bad variant) = true, want false")
	}
}

func TestInjectAndReplaceID(t *testing.T) {
	gen := GeneratorUUIDV7{}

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

	var nilCtx context.Context
	nilCtxResult, err := gen.InjectID(nilCtx)
	if err != nil {
		t.Fatalf("InjectID(nil): %v", err)
	}
	if id, ok := ctxid.FromCtx(nilCtxResult); !ok || id == "" {
		t.Fatalf("FromCtx(InjectID(nil)) = (%q, %v), want generated ID", id, ok)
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
		t.Fatalf("FromCtx(replaced) = (%q, %v), want new UUIDv7", newID, ok)
	}
	if err := gen.ValidateID(newID); err != nil {
		t.Fatalf("ValidateID(%q): %v", newID, err)
	}

	replacedNil, err := gen.ReplaceID(nilCtx)
	if err != nil {
		t.Fatalf("ReplaceID(nil): %v", err)
	}
	if id, ok := ctxid.FromCtx(replacedNil); !ok || id == "" {
		t.Fatalf("FromCtx(ReplaceID(nil)) = (%q, %v), want generated ID", id, ok)
	}
}
