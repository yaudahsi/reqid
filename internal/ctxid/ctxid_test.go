package ctxid

import (
	"context"
	"errors"
	"testing"

	"github.com/yaudahsi/reqid/internal/reqiderr"
)

type otherContextKey struct{}

type stubGenerator struct {
	id    string
	err   error
	calls int
}

func (g *stubGenerator) GenerateID() (string, error) {
	g.calls++
	return g.id, g.err
}

func TestWithCtxStoresID(t *testing.T) {
	ctx, err := WithCtx(context.Background(), "req-123")
	if err != nil {
		t.Fatalf("WithCtx: %v", err)
	}

	got, ok := FromCtx(ctx)
	if !ok || got != "req-123" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", got, ok, "req-123")
	}
	if got := ctx.Value(key); got != "req-123" {
		t.Fatalf("ctx.Value(key) = %v, want %q", got, "req-123")
	}

	child := context.WithValue(ctx, otherContextKey{}, "other")
	if got, ok := FromCtx(child); !ok || got != "req-123" {
		t.Fatalf("FromCtx(child) = (%q, %v), want (%q, true)", got, ok, "req-123")
	}

	replaced, err := WithCtx(ctx, "req-456")
	if err != nil {
		t.Fatalf("WithCtx(replaced): %v", err)
	}
	if got, _ := FromCtx(replaced); got != "req-456" {
		t.Fatalf("replaced ID = %q, want %q", got, "req-456")
	}
	if got, _ := FromCtx(ctx); got != "req-123" {
		t.Fatalf("parent ctx changed to %q", got)
	}
}

func TestWithCtxEmptyID(t *testing.T) {
	ctx, err := WithCtx(context.Background(), "")
	if !errors.Is(err, reqiderr.ErrEmptyID) {
		t.Fatalf("WithCtx error = %v, want %v", err, reqiderr.ErrEmptyID)
	}
	var coded *reqiderr.Error
	if !errors.As(err, &coded) || coded.Code != reqiderr.CodeEmptyID {
		t.Fatalf("WithCtx error = %v, want code %q", err, reqiderr.CodeEmptyID)
	}
	if ctx == nil {
		t.Fatalf("WithCtx(empty) context = %v, want non-nil", ctx)
	}
	if ctx != context.Background() {
		t.Fatalf("WithCtx(empty) context = %v, want original context", ctx)
	}

	var nilCtx context.Context
	ctx, err = WithCtx(nilCtx, "")
	if !errors.Is(err, reqiderr.ErrEmptyID) {
		t.Fatalf("WithCtx(nil, empty) error = %v, want %v", err, reqiderr.ErrEmptyID)
	}
	if ctx == nil {
		t.Fatalf("WithCtx(nil, empty) context = %v, want non-nil", ctx)
	}
	if ctx != context.Background() {
		t.Fatalf("WithCtx(nil, empty) context = %v, want background context", ctx)
	}
}

func TestWithCtxNilContext(t *testing.T) {
	var nilCtx context.Context
	ctx, err := WithCtx(nilCtx, "req-1")
	if err != nil {
		t.Fatalf("WithCtx: %v", err)
	}

	if got, ok := FromCtx(ctx); !ok || got != "req-1" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", got, ok, "req-1")
	}
}

func TestFromCtxMissing(t *testing.T) {
	if id, ok := FromCtx(context.Background()); ok || id != "" {
		t.Fatalf("FromCtx(background) = (%q, %v), want (\"\", false)", id, ok)
	}

	var nilCtx context.Context
	if id, ok := FromCtx(nilCtx); ok || id != "" {
		t.Fatalf("FromCtx(nil) = (%q, %v), want (\"\", false)", id, ok)
	}

	empty := context.WithValue(context.Background(), key, "")
	if id, ok := FromCtx(empty); ok || id != "" {
		t.Fatalf("FromCtx(empty value) = (%q, %v), want (\"\", false)", id, ok)
	}
}

func TestInjectGeneratesWhenMissing(t *testing.T) {
	gen := &stubGenerator{id: "generated-1"}

	ctx, err := Inject(context.Background(), gen)
	if err != nil {
		t.Fatalf("Inject: %v", err)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID calls = %d, want 1", gen.calls)
	}
	if got, ok := FromCtx(ctx); !ok || got != "generated-1" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", got, ok, "generated-1")
	}
}

func TestInjectNilContext(t *testing.T) {
	gen := &stubGenerator{id: "generated-1"}

	var nilCtx context.Context
	ctx, err := Inject(nilCtx, gen)
	if err != nil {
		t.Fatalf("Inject: %v", err)
	}
	if got, ok := FromCtx(ctx); !ok || got != "generated-1" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", got, ok, "generated-1")
	}
}

func TestInjectKeepsExistingID(t *testing.T) {
	gen := &stubGenerator{id: "generated-1"}
	ctx, err := WithCtx(context.Background(), "existing")
	if err != nil {
		t.Fatalf("WithCtx: %v", err)
	}

	got, err := Inject(ctx, gen)
	if err != nil {
		t.Fatalf("Inject: %v", err)
	}
	if got != ctx {
		t.Fatal("Inject returned a different context for an existing ID")
	}
	if gen.calls != 0 {
		t.Fatalf("GenerateID calls = %d, want 0", gen.calls)
	}
	if id, _ := FromCtx(got); id != "existing" {
		t.Fatalf("ID = %q, want %q", id, "existing")
	}
}

func TestReplaceReplacesExistingID(t *testing.T) {
	gen := &stubGenerator{id: "generated-1"}
	ctx, err := WithCtx(context.Background(), "existing")
	if err != nil {
		t.Fatalf("WithCtx: %v", err)
	}

	got, err := Replace(ctx, gen)
	if err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID calls = %d, want 1", gen.calls)
	}
	if id, _ := FromCtx(got); id != "generated-1" {
		t.Fatalf("ID = %q, want %q", id, "generated-1")
	}
	if id, _ := FromCtx(ctx); id != "existing" {
		t.Fatalf("parent ctx changed to %q", id)
	}
}

func TestReplaceMissingID(t *testing.T) {
	gen := &stubGenerator{id: "generated-1"}
	ctx := context.Background()

	got, err := Replace(ctx, gen)
	if err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID calls = %d, want 1", gen.calls)
	}
	if id, _ := FromCtx(got); id != "generated-1" {
		t.Fatalf("ID = %q, want %q", id, "generated-1")
	}
}

func TestReplaceEmptyStoredID(t *testing.T) {
	gen := &stubGenerator{id: "generated-1"}
	ctx := context.WithValue(context.Background(), key, "")

	got, err := Replace(ctx, gen)
	if err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID calls = %d, want 1", gen.calls)
	}
	if id, ok := FromCtx(got); !ok || id != "generated-1" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", id, ok, "generated-1")
	}
}

func TestReplaceNilContext(t *testing.T) {
	gen := &stubGenerator{id: "generated-1"}

	var nilCtx context.Context
	ctx, err := Replace(nilCtx, gen)
	if err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if id, ok := FromCtx(ctx); !ok || id != "generated-1" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", id, ok, "generated-1")
	}
}

func TestReplaceGenerateError(t *testing.T) {
	wantErr := errors.New("generate failed")
	gen := &stubGenerator{err: wantErr}
	ctx, err := WithCtx(context.Background(), "existing")
	if err != nil {
		t.Fatalf("WithCtx: %v", err)
	}

	got, err := Replace(ctx, gen)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Replace error = %v, want %v", err, wantErr)
	}
	if got != ctx {
		t.Fatal("Replace did not return the original context on error")
	}
	if id, _ := FromCtx(got); id != "existing" {
		t.Fatalf("ID = %q, want %q", id, "existing")
	}
}

func TestFromCtxWrongValueType(t *testing.T) {
	ctx := context.WithValue(context.Background(), key, 123)
	if id, ok := FromCtx(ctx); ok || id != "" {
		t.Fatalf("FromCtx(wrong type) = (%q, %v), want (\"\", false)", id, ok)
	}
}

func TestInjectGenerateError(t *testing.T) {
	wantErr := errors.New("generate failed")
	gen := &stubGenerator{err: wantErr}
	ctx := context.Background()

	got, err := Inject(ctx, gen)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Inject error = %v, want %v", err, wantErr)
	}
	if got != ctx {
		t.Fatal("Inject did not return the original context on error")
	}
	if id, ok := FromCtx(got); ok || id != "" {
		t.Fatalf("FromCtx(got) = (%q, %v), want (\"\", false)", id, ok)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID calls = %d, want 1", gen.calls)
	}
}

func TestInjectExistingSkipsFailingGenerator(t *testing.T) {
	wantErr := errors.New("generate failed")
	gen := &stubGenerator{err: wantErr}
	ctx, err := WithCtx(context.Background(), "existing")
	if err != nil {
		t.Fatalf("WithCtx: %v", err)
	}

	got, err := Inject(ctx, gen)
	if err != nil {
		t.Fatalf("Inject(existing) error = %v, want nil", err)
	}
	if got != ctx {
		t.Fatal("Inject(existing) returned a different context")
	}
	if gen.calls != 0 {
		t.Fatalf("GenerateID calls = %d, want 0", gen.calls)
	}
}

func TestInjectEmptyStoredIDGeneratesNewID(t *testing.T) {
	gen := &stubGenerator{id: "generated-1"}
	ctx := context.WithValue(context.Background(), key, "")

	got, err := Inject(ctx, gen)
	if err != nil {
		t.Fatalf("Inject(empty stored): %v", err)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID calls = %d, want 1", gen.calls)
	}
	if id, ok := FromCtx(got); !ok || id != "generated-1" {
		t.Fatalf("FromCtx = (%q, %v), want (%q, true)", id, ok, "generated-1")
	}
}

func TestInjectEmptyGeneratedIDReturnsError(t *testing.T) {
	gen := &stubGenerator{id: ""}
	ctx := context.Background()

	got, err := Inject(ctx, gen)
	if !errors.Is(err, reqiderr.ErrEmptyID) {
		t.Fatalf("Inject error = %v, want %v", err, reqiderr.ErrEmptyID)
	}
	if got != ctx {
		t.Fatalf("Inject context = %v, want original context", got)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID calls = %d, want 1", gen.calls)
	}
}

func TestReplaceGenerateErrorOnMissingID(t *testing.T) {
	wantErr := errors.New("generate failed")
	gen := &stubGenerator{err: wantErr}
	ctx := context.Background()

	got, err := Replace(ctx, gen)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Replace error = %v, want %v", err, wantErr)
	}
	if got != ctx {
		t.Fatal("Replace did not return the original context on error")
	}
	if id, ok := FromCtx(got); ok || id != "" {
		t.Fatalf("FromCtx(got) = (%q, %v), want (\"\", false)", id, ok)
	}
	if gen.calls != 1 {
		t.Fatalf("GenerateID calls = %d, want 1", gen.calls)
	}
}
