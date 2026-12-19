package reqid_test

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"testing"
	"uuid"

	"github.com/yaudahsi/reqid"
)

func mustWithCtx(t *testing.T, ctx context.Context, id string) context.Context {
	t.Helper()
	got, err := reqid.WithCtx(ctx, id)
	if err != nil {
		t.Fatalf("WithCtx(%q): %v", id, err)
	}
	return got
}

func mustNewRandom(t *testing.T, opts ...reqid.RandomOption) reqid.Generator {
	t.Helper()
	gen, err := reqid.NewRandom(opts...)
	if err != nil {
		t.Fatalf("NewRandom: %v", err)
	}
	return gen
}

func TestUUIDv7Generator(t *testing.T) {
	for name, gen := range map[string]reqid.Generator{
		"New":       reqid.New(),
		"NewUUIDv7": reqid.NewUUIDv7(),
	} {
		t.Run(name, func(t *testing.T) {
			id, err := gen.GenerateID()
			if err != nil {
				t.Fatalf("GenerateID: %v", err)
			}
			if err := gen.ValidateID(id); err != nil {
				t.Fatalf("ValidateID(%q): %v", id, err)
			}
			if err := gen.ValidateID("not-a-uuid"); err == nil {
				t.Fatal("ValidateID accepted invalid id")
			}
		})
	}
}

func TestRandomGenerator(t *testing.T) {
	tests := []struct {
		name    string
		opts    []reqid.RandomOption
		wantLen int
	}{
		{name: "default", wantLen: 22},
		{name: "size16", opts: []reqid.RandomOption{reqid.WithSize(reqid.Size16)}, wantLen: 22},
		{name: "size24", opts: []reqid.RandomOption{reqid.WithSize(reqid.Size24)}, wantLen: 32},
		{name: "size32", opts: []reqid.RandomOption{reqid.WithSize(reqid.Size32)}, wantLen: 43},
		{
			name:    "size16 hex",
			opts:    []reqid.RandomOption{reqid.WithSize(reqid.Size16), reqid.WithEncoding(reqid.EncodingHex)},
			wantLen: 32,
		},
		{
			name:    "size24 hex",
			opts:    []reqid.RandomOption{reqid.WithSize(reqid.Size24), reqid.WithEncoding(reqid.EncodingHex)},
			wantLen: 48,
		},
		{
			name:    "size32 hex",
			opts:    []reqid.RandomOption{reqid.WithSize(reqid.Size32), reqid.WithEncoding(reqid.EncodingHex)},
			wantLen: 64,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := mustNewRandom(t, tt.opts...)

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
			if err := gen.ValidateID(id + "x"); err == nil {
				t.Fatal("ValidateID accepted tampered id")
			}
		})
	}
}

type customGenerator struct{}

func (customGenerator) GenerateID() (string, error) { return "custom-id", nil }
func (c customGenerator) InjectID(ctx context.Context) (context.Context, error) {
	if _, ok := reqid.FromCtx(ctx); ok {
		return ctx, nil
	}
	return c.ReplaceID(ctx)
}
func (c customGenerator) ReplaceID(ctx context.Context) (context.Context, error) {
	id, err := c.GenerateID()
	if err != nil {
		return ctx, err
	}
	return reqid.WithCtx(ctx, id)
}
func (customGenerator) ValidateID(id string) error {
	if id != "custom-id" {
		return errInvalidCustomID
	}
	return nil
}

var errInvalidCustomID = &customIDError{}

type customIDError struct{}

func (*customIDError) Error() string { return "invalid custom id" }

func TestCustomGeneratorSatisfiesContract(t *testing.T) {
	var gen reqid.Generator = customGenerator{}
	id, err := gen.GenerateID()
	if err != nil {
		t.Fatal(err)
	}
	if err := gen.ValidateID(id); err != nil {
		t.Fatal(err)
	}
}

func TestErrorCodes(t *testing.T) {
	requireCodedError := func(t *testing.T, err error, wantSentinel error, wantCode reqid.ErrorCode) {
		t.Helper()
		if !errors.Is(err, wantSentinel) {
			t.Fatalf("errors.Is(%v, %v) = false", err, wantSentinel)
		}
		var coded *reqid.Error
		if !errors.As(err, &coded) {
			t.Fatalf("errors.As(%T, *reqid.Error) = false", err)
		}
		if coded.Code != wantCode {
			t.Fatalf("code = %q, want %q", coded.Code, wantCode)
		}
	}

	uuidGen := reqid.New()
	requireCodedError(t, uuidGen.ValidateID("not-a-uuid"), reqid.ErrInvalidUUID, reqid.CodeInvalidUUID)
	requireCodedError(t, uuidGen.ValidateID(uuid.NewV4().String()), reqid.ErrInvalidUUIDVersion, reqid.CodeInvalidUUIDVersion)

	randomGen := mustNewRandom(t)
	requireCodedError(t, randomGen.ValidateID("short"), reqid.ErrInvalidID, reqid.CodeInvalidID)
}

func TestWithCtxAndFromCtx(t *testing.T) {
	ctx := mustWithCtx(t, context.Background(), "req-123")
	if got, ok := reqid.FromCtx(ctx); !ok || got != "req-123" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", got, ok, "req-123")
	}
	if got := ctx.Value(reqid.Key); got != "req-123" {
		t.Fatalf("ctx.Value(reqid.Key) = %v, want %q", got, "req-123")
	}
	if _, ok := reqid.FromCtx(context.Background()); ok {
		t.Fatal("FromCtx reported an ID on an empty context")
	}

	var nilCtx context.Context
	nilCtxResult, err := reqid.WithCtx(nilCtx, "req-nil")
	if err != nil {
		t.Fatalf("WithCtx(nil): %v", err)
	}
	if got, ok := reqid.FromCtx(nilCtxResult); !ok || got != "req-nil" {
		t.Fatalf("FromCtx(nil ctx) = (%q, %v), want (%q, true)", got, ok, "req-nil")
	}

	empty, err := reqid.WithCtx(context.Background(), "")
	if !errors.Is(err, reqid.ErrEmptyID) {
		t.Fatalf("WithCtx(empty) error = %v, want %v", err, reqid.ErrEmptyID)
	}
	requireErrorCode(t, err, reqid.CodeEmptyID)
	if empty == nil {
		t.Fatalf("WithCtx(empty) context = %v, want non-nil", empty)
	}
	if empty != context.Background() {
		t.Fatalf("WithCtx(empty) context = %v, want original context", empty)
	}

	storedEmpty := context.WithValue(context.Background(), reqid.Key, "")
	if got, ok := reqid.FromCtx(storedEmpty); ok || got != "" {
		t.Fatalf("FromCtx(empty value) = (%q, %v), want (\"\", false)", got, ok)
	}
}

type failingGenerator struct{}

var errGenerateFailed = errors.New("generate failed")

func (failingGenerator) GenerateID() (string, error) { return "", errGenerateFailed }
func (failingGenerator) ValidateID(string) error     { return nil }
func (g failingGenerator) InjectID(ctx context.Context) (context.Context, error) {
	if _, ok := reqid.FromCtx(ctx); ok {
		return ctx, nil
	}
	return g.ReplaceID(ctx)
}
func (g failingGenerator) ReplaceID(ctx context.Context) (context.Context, error) {
	id, err := g.GenerateID()
	if err != nil {
		return ctx, err
	}
	return reqid.WithCtx(ctx, id)
}

type countingGenerator struct {
	calls int
}

func (g *countingGenerator) GenerateID() (string, error) {
	g.calls++
	return "generated-id", nil
}
func (*countingGenerator) ValidateID(string) error { return nil }
func (g *countingGenerator) InjectID(ctx context.Context) (context.Context, error) {
	if _, ok := reqid.FromCtx(ctx); ok {
		return ctx, nil
	}
	return g.ReplaceID(ctx)
}
func (g *countingGenerator) ReplaceID(ctx context.Context) (context.Context, error) {
	id, err := g.GenerateID()
	if err != nil {
		return ctx, err
	}
	return reqid.WithCtx(ctx, id)
}

func TestInjectID(t *testing.T) {
	for name, gen := range map[string]reqid.Generator{
		"New":    reqid.New(),
		"Random": mustNewRandom(t),
	} {
		t.Run(name, func(t *testing.T) {
			ctx, err := gen.InjectID(context.Background())
			if err != nil {
				t.Fatalf("InjectID: %v", err)
			}
			id, ok := reqid.FromCtx(ctx)
			if !ok || id == "" {
				t.Fatalf("FromCtx = (%q, %v), want generated ID", id, ok)
			}
			if err := gen.ValidateID(id); err != nil {
				t.Fatalf("ValidateID(%q): %v", id, err)
			}

			existing := mustWithCtx(t, context.Background(), "keep-me")
			same, err := gen.InjectID(existing)
			if err != nil {
				t.Fatalf("InjectID(existing): %v", err)
			}
			if same != existing {
				t.Fatal("InjectID replaced the context when an ID already existed")
			}
			if got, _ := reqid.FromCtx(same); got != "keep-me" {
				t.Fatalf("existing ID changed to %q", got)
			}

			replaced, err := gen.ReplaceID(existing)
			if err != nil {
				t.Fatalf("ReplaceID: %v", err)
			}
			replacedID, ok := reqid.FromCtx(replaced)
			if !ok || replacedID == "" {
				t.Fatalf("replaced FromCtx = (%q, %v), want generated ID", replacedID, ok)
			}
			if replacedID == "keep-me" {
				t.Fatal("ReplaceID did not replace the existing ID")
			}
			if err := gen.ValidateID(replacedID); err != nil {
				t.Fatalf("ValidateID(%q): %v", replacedID, err)
			}
		})
	}
}

func TestInjectIDSkipsGenerationWhenPresent(t *testing.T) {
	gen := &countingGenerator{}
	ctx := mustWithCtx(t, context.Background(), "existing")

	got, err := gen.InjectID(ctx)
	if err != nil {
		t.Fatalf("InjectID: %v", err)
	}
	if got != ctx {
		t.Fatal("InjectID returned a new context for an existing ID")
	}
	if gen.calls != 0 {
		t.Fatalf("GenerateID called %d times, want 0", gen.calls)
	}

	if _, err := gen.ReplaceID(ctx); err != nil {
		t.Fatalf("ReplaceID: %v", err)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID called %d times after ReplaceID, want 1", gen.calls)
	}
}

func TestInjectIDEmptyStoredValueGenerates(t *testing.T) {
	gen := &countingGenerator{}
	ctx := context.WithValue(context.Background(), reqid.Key, "")

	got, err := gen.InjectID(ctx)
	if err != nil {
		t.Fatalf("InjectID: %v", err)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID called %d times, want 1", gen.calls)
	}
	if id, ok := reqid.FromCtx(got); !ok || id != "generated-id" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", id, ok, "generated-id")
	}
}

func TestReplaceIDMissing(t *testing.T) {
	for name, gen := range map[string]reqid.Generator{
		"New":    reqid.New(),
		"Random": mustNewRandom(t),
	} {
		t.Run(name, func(t *testing.T) {
			ctx, err := gen.ReplaceID(context.Background())
			if err != nil {
				t.Fatalf("ReplaceID: %v", err)
			}
			id, ok := reqid.FromCtx(ctx)
			if !ok || id == "" {
				t.Fatalf("FromCtx = (%q, %v), want generated ID", id, ok)
			}
			if err := gen.ValidateID(id); err != nil {
				t.Fatalf("ValidateID(%q): %v", id, err)
			}
		})
	}
}

func TestReplaceIDGenerateError(t *testing.T) {
	ctx := mustWithCtx(t, context.Background(), "existing")
	got, err := failingGenerator{}.ReplaceID(ctx)
	if !errors.Is(err, errGenerateFailed) {
		t.Fatalf("ReplaceID error = %v, want %v", err, errGenerateFailed)
	}
	if got != ctx {
		t.Fatal("ReplaceID did not return the original context on error")
	}
	if id, _ := reqid.FromCtx(got); id != "existing" {
		t.Fatalf("ID = %q, want %q", id, "existing")
	}
}

func TestErrorCodesAreUnique(t *testing.T) {
	codes := []reqid.ErrorCode{
		reqid.CodeInvalidID,
		reqid.CodeInvalidUUID,
		reqid.CodeInvalidUUIDVersion,
		reqid.CodeInvalidUUIDVariant,
		reqid.CodeInvalidConfig,
		reqid.CodeUnsupportedSize,
		reqid.CodeUnsupportedEncoding,
		reqid.CodeRandomReadFailed,
		reqid.CodeEmptyID,
		reqid.CodeUnknown,
	}
	seen := make(map[reqid.ErrorCode]bool, len(codes))
	for _, code := range codes {
		if code == "" {
			t.Fatal("empty error code")
		}
		if seen[code] {
			t.Fatalf("duplicate error code %q", code)
		}
		seen[code] = true
	}
}

func TestRandomGeneratorBadCases(t *testing.T) {
	gen := mustNewRandom(t)

	for _, id := range []string{
		"",
		"short",
		strings.Repeat("a", 21),
		strings.Repeat("a", 23),
		strings.Repeat("!", 22),
	} {
		t.Run(id, func(t *testing.T) {
			err := gen.ValidateID(id)
			if !errors.Is(err, reqid.ErrInvalidID) {
				t.Fatalf("ValidateID(%q) = %v, want ErrInvalidID", id, err)
			}
			requireErrorCode(t, err, reqid.CodeInvalidID)
		})
	}

	hexGen := mustNewRandom(t, reqid.WithEncoding(reqid.EncodingHex))
	id, err := hexGen.GenerateID()
	if err != nil {
		t.Fatalf("GenerateID: %v", err)
	}
	if id != strings.ToLower(id) {
		t.Fatalf("hex ID %q is not lowercase", id)
	}
	if err := hexGen.ValidateID(strings.ToUpper(id)); !errors.Is(err, reqid.ErrInvalidID) {
		t.Fatalf("ValidateID(uppercase hex) = %v, want ErrInvalidID", err)
	} else {
		requireErrorCode(t, err, reqid.CodeInvalidID)
	}
	if err := gen.ValidateID(strings.Repeat("A", 21) + "B"); !errors.Is(err, reqid.ErrInvalidID) {
		t.Fatalf("ValidateID(non-canonical base64url) = %v, want ErrInvalidID", err)
	} else {
		requireErrorCode(t, err, reqid.CodeInvalidID)
	}
	for _, bad := range []string{
		strings.Repeat("g", 32),
		strings.Repeat("a", 31),
		strings.Repeat("a", 33),
	} {
		err := hexGen.ValidateID(bad)
		if !errors.Is(err, reqid.ErrInvalidID) {
			t.Fatalf("ValidateID(%q) = %v, want ErrInvalidID", bad, err)
		}
		requireErrorCode(t, err, reqid.CodeInvalidID)
	}
}

func TestRandomUnsupportedOptions(t *testing.T) {
	tests := []struct {
		name     string
		opts     []reqid.RandomOption
		sentinel error
		code     reqid.ErrorCode
	}{
		{
			name:     "zero size",
			opts:     []reqid.RandomOption{reqid.WithSize(reqid.Size(0))},
			sentinel: reqid.ErrUnsupportedSize,
			code:     reqid.CodeUnsupportedSize,
		},
		{
			name:     "unsupported size",
			opts:     []reqid.RandomOption{reqid.WithSize(reqid.Size(999))},
			sentinel: reqid.ErrUnsupportedSize,
			code:     reqid.CodeUnsupportedSize,
		},
		{
			name:     "zero encoding",
			opts:     []reqid.RandomOption{reqid.WithEncoding(reqid.Encoding(0))},
			sentinel: reqid.ErrUnsupportedEncoding,
			code:     reqid.CodeUnsupportedEncoding,
		},
		{
			name:     "unsupported encoding",
			opts:     []reqid.RandomOption{reqid.WithEncoding(reqid.Encoding(999))},
			sentinel: reqid.ErrUnsupportedEncoding,
			code:     reqid.CodeUnsupportedEncoding,
		},
		{
			name: "unsupported size and encoding",
			opts: []reqid.RandomOption{
				reqid.WithSize(reqid.Size(999)),
				reqid.WithEncoding(reqid.Encoding(999)),
			},
			sentinel: reqid.ErrUnsupportedEncoding,
			code:     reqid.CodeUnsupportedEncoding,
		},
		{
			name: "invalid option overrides valid option",
			opts: []reqid.RandomOption{
				reqid.WithSize(reqid.Size32),
				reqid.WithEncoding(reqid.EncodingHex),
				reqid.WithSize(reqid.Size(0)),
			},
			sentinel: reqid.ErrUnsupportedSize,
			code:     reqid.CodeUnsupportedSize,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen, err := reqid.NewRandom(tt.opts...)
			if gen != nil {
				t.Fatalf("NewRandom returned generator %v, want nil on invalid config", gen)
			}
			if !errors.Is(err, tt.sentinel) {
				t.Fatalf("NewRandom error = %v, want %v", err, tt.sentinel)
			}
			requireErrorCode(t, err, tt.code)
		})
	}
}

func TestUUIDBadCases(t *testing.T) {
	gen := reqid.New()
	valid := uuid.NewV7().String()

	for _, tc := range []struct {
		name     string
		id       string
		sentinel error
		code     reqid.ErrorCode
	}{
		{
			name:     "empty",
			id:       "",
			sentinel: reqid.ErrInvalidUUID,
			code:     reqid.CodeInvalidUUID,
		},
		{
			name:     "malformed",
			id:       "not-a-uuid",
			sentinel: reqid.ErrInvalidUUID,
			code:     reqid.CodeInvalidUUID,
		},
		{
			name:     "uppercase",
			id:       strings.ToUpper(valid),
			sentinel: reqid.ErrInvalidUUID,
			code:     reqid.CodeInvalidUUID,
		},
		{
			name:     "no hyphens",
			id:       strings.ReplaceAll(valid, "-", ""),
			sentinel: reqid.ErrInvalidUUID,
			code:     reqid.CodeInvalidUUID,
		},
		{
			name:     "braced",
			id:       "{" + valid + "}",
			sentinel: reqid.ErrInvalidUUID,
			code:     reqid.CodeInvalidUUID,
		},
		{
			name:     "urn",
			id:       "urn:uuid:" + valid,
			sentinel: reqid.ErrInvalidUUID,
			code:     reqid.CodeInvalidUUID,
		},
		{
			name:     "wrong version",
			id:       uuid.NewV4().String(),
			sentinel: reqid.ErrInvalidUUIDVersion,
			code:     reqid.CodeInvalidUUIDVersion,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := gen.ValidateID(tc.id)
			if !errors.Is(err, tc.sentinel) {
				t.Fatalf("ValidateID(%q) = %v, want %v", tc.id, err, tc.sentinel)
			}
			requireErrorCode(t, err, tc.code)
		})
	}

	badVariant := uuid.NewV7()
	badVariant[8] = 0x00
	err := gen.ValidateID(badVariant.String())
	if !errors.Is(err, reqid.ErrInvalidUUIDVariant) {
		t.Fatalf("ValidateID(bad variant) = %v, want ErrInvalidUUIDVariant", err)
	}
	requireErrorCode(t, err, reqid.CodeInvalidUUIDVariant)
}

func requireErrorCode(t *testing.T, err error, want reqid.ErrorCode) *reqid.Error {
	t.Helper()
	var coded *reqid.Error
	if !errors.As(err, &coded) {
		t.Fatalf("errors.As(%T, *reqid.Error) = false", err)
	}
	if coded.Code != want {
		t.Fatalf("code = %q, want %q", coded.Code, want)
	}
	return coded
}

func TestErrorFieldsAndNilSafety(t *testing.T) {
	err := reqid.New().ValidateID("not-a-uuid")
	if err == nil {
		t.Fatal("ValidateID accepted invalid UUID")
	}
	coded := requireErrorCode(t, err, reqid.CodeInvalidUUID)
	if coded.Message == "" {
		t.Fatal("Error.Message is empty")
	}
	if coded.Cause == nil {
		t.Fatal("Error.Cause is nil for parse failure")
	}
	if got := coded.Unwrap(); got != coded.Cause {
		t.Fatalf("Unwrap() = %v, want %v", got, coded.Cause)
	}
	if !errors.Is(err, reqid.ErrInvalidUUID) {
		t.Fatalf("errors.Is(%v, ErrInvalidUUID) = false", err)
	}
	if errors.Is(err, reqid.ErrInvalidID) {
		t.Fatalf("errors.Is(%v, ErrInvalidID) = true", err)
	}
	if formatted := coded.Error(); !strings.Contains(formatted, string(coded.Code)) ||
		!strings.Contains(formatted, coded.Message) {
		t.Fatalf("Error() = %q, want code and message", formatted)
	}

	var nilErr *reqid.Error
	if got := nilErr.Error(); got != "<nil>" {
		t.Fatalf("nil Error() = %q, want %q", got, "<nil>")
	}
	if got := nilErr.Unwrap(); got != nil {
		t.Fatalf("nil Unwrap() = %v, want nil", got)
	}
	if nilErr.Is(reqid.ErrInvalidID) {
		t.Fatal("nil Is() = true, want false")
	}
}

func TestSentinelErrorsMatchCodes(t *testing.T) {
	tests := []struct {
		err  error
		code reqid.ErrorCode
	}{
		{reqid.ErrInvalidID, reqid.CodeInvalidID},
		{reqid.ErrInvalidUUID, reqid.CodeInvalidUUID},
		{reqid.ErrInvalidUUIDVersion, reqid.CodeInvalidUUIDVersion},
		{reqid.ErrInvalidUUIDVariant, reqid.CodeInvalidUUIDVariant},
		{reqid.ErrInvalidConfig, reqid.CodeInvalidConfig},
		{reqid.ErrUnsupportedSize, reqid.CodeUnsupportedSize},
		{reqid.ErrUnsupportedEncoding, reqid.CodeUnsupportedEncoding},
		{reqid.ErrRandomReadFailed, reqid.CodeRandomReadFailed},
		{reqid.ErrEmptyID, reqid.CodeEmptyID},
	}

	for _, tt := range tests {
		coded := requireErrorCode(t, tt.err, tt.code)
		if !errors.Is(tt.err, tt.err) {
			t.Fatalf("errors.Is(%v, itself) = false", tt.err)
		}
		if coded.Cause != nil {
			t.Fatalf("%v has cause %v, want nil", tt.code, coded.Cause)
		}
	}
}

func TestInjectKeepsInvalidExistingID(t *testing.T) {
	gen := reqid.New()
	ctx := mustWithCtx(t, context.Background(), "not-a-valid-id")

	got, err := gen.InjectID(ctx)
	if err != nil {
		t.Fatalf("InjectID: %v", err)
	}
	if got != ctx {
		t.Fatal("InjectID replaced an existing invalid ID")
	}
	if id, ok := reqid.FromCtx(got); !ok || id != "not-a-valid-id" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", id, ok, "not-a-valid-id")
	}
	if err := gen.ValidateID("not-a-valid-id"); err == nil {
		t.Fatal("ValidateID accepted invalid ID")
	}
}

func TestInjectIDGenerateError(t *testing.T) {
	ctx := mustWithCtx(t, context.Background(), "existing")
	gen := failingGenerator{}

	got, err := gen.InjectID(context.Background())
	if !errors.Is(err, errGenerateFailed) {
		t.Fatalf("InjectID error = %v, want %v", err, errGenerateFailed)
	}
	if _, ok := reqid.FromCtx(got); ok {
		t.Fatal("InjectID stored an ID on generation failure")
	}

	// InjectID skips generation and returns the context unchanged when an ID
	// already exists, even if the generator would fail.
	kept, err := gen.InjectID(ctx)
	if err != nil {
		t.Fatalf("InjectID(existing): %v", err)
	}
	if kept != ctx {
		t.Fatal("InjectID(existing) returned a different context")
	}
}

func TestRandomGeneratorConcurrentUse(t *testing.T) {
	gen := mustNewRandom(t)

	const workers = 16
	ids := make(chan string, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := gen.GenerateID()
			if err != nil {
				t.Errorf("GenerateID: %v", err)
				return
			}
			if err := gen.ValidateID(id); err != nil {
				t.Errorf("ValidateID(%q): %v", id, err)
				return
			}
			ids <- id
		}()
	}
	wg.Wait()
	close(ids)

	seen := make(map[string]bool, workers)
	for id := range ids {
		if seen[id] {
			t.Fatalf("duplicate generated ID %q", id)
		}
		seen[id] = true
	}
	if len(seen) != workers {
		t.Fatalf("generated %d IDs, want %d", len(seen), workers)
	}
}

func FuzzUUIDv7ValidateID(f *testing.F) {
	gen := reqid.New()
	validID, err := gen.GenerateID()
	if err != nil {
		f.Fatalf("GenerateID: %v", err)
	}
	f.Add(validID)
	f.Add("")
	f.Add("not-a-uuid")
	f.Add(strings.ToUpper(validID))
	f.Add("urn:uuid:" + validID)
	f.Fuzz(func(t *testing.T, id string) {
		if err := gen.ValidateID(id); err == nil {
			if len(id) != 36 {
				t.Fatalf("ValidateID(%q) = nil, want length 36", id)
			}
			if id != strings.ToLower(id) {
				t.Fatalf("ValidateID(%q) = nil, want lowercase canonical form", id)
			}
		}
	})
}

func FuzzRandomValidateID(f *testing.F) {
	gen, err := reqid.NewRandom()
	if err != nil {
		f.Fatalf("NewRandom: %v", err)
	}
	validID, err := gen.GenerateID()
	if err != nil {
		f.Fatalf("GenerateID: %v", err)
	}
	f.Add(validID)
	f.Add("")
	f.Add("short")
	f.Add(strings.Repeat("A", 21) + "B")
	f.Fuzz(func(t *testing.T, id string) {
		if err := gen.ValidateID(id); err == nil {
			if len(id) != 22 {
				t.Fatalf("ValidateID(%q) = nil, want length 22", id)
			}
			decoded, err := base64.RawURLEncoding.Strict().DecodeString(id)
			if err != nil {
				t.Fatalf("ValidateID(%q) = nil, decode: %v", id, err)
			}
			if base64.RawURLEncoding.EncodeToString(decoded) != id {
				t.Fatalf("ValidateID(%q) = nil, want canonical base64url", id)
			}
		}
	})
}
