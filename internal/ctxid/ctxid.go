package ctxid

import (
	"context"

	"github.com/yaudahsi/reqid/internal/reqiderr"
)

type contextKey struct{}

// Key is the context key under which the request ID is stored.
var Key = contextKey{}

type generator interface {
	GenerateID() (string, error)
}

// WithCtx returns a context carrying id.
func WithCtx(ctx context.Context, id string) (context.Context, error) {
	if id == "" {
		return nil, reqiderr.ErrEmptyID
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, Key, id), nil
}

// FromCtx returns the ID stored in ctx and whether one was present.
//
// Always Check the value of ID
func FromCtx(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}

	id, ok := ctx.Value(Key).(string)
	if id == "" {
		return "", false
	}
	return id, ok
}

// Inject stores a generated ID only when the context does not already hold one.
func Inject(ctx context.Context, gen generator) (context.Context, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if id, ok := FromCtx(ctx); ok {
		if id == "" {
			return store(ctx, gen)
		}
		return ctx, nil
	}
	return store(ctx, gen)
}

// Replace always generates a new ID and stores it, overwriting any existing one.
func Replace(ctx context.Context, gen generator) (context.Context, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return store(ctx, gen)
}

func store(ctx context.Context, gen generator) (context.Context, error) {
	id, err := gen.GenerateID()
	if err != nil {
		return ctx, err
	}
	return WithCtx(ctx, id)
}
