package ctxid

import "context"

type contextKey struct{}

// Key is the context key under which the request ID is stored.
var Key = contextKey{}

type generator interface {
	GenerateID() (string, error)
}

// WithCtx returns a context carrying id.
func WithCtx(ctx context.Context, id string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, Key, id)
}

// FromCtx returns the ID stored in ctx and whether one was present.
func FromCtx(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	id, ok := ctx.Value(Key).(string)
	return id, ok
}

// Inject stores a generated ID only when the context does not already hold one.
func Inject(ctx context.Context, gen generator) (context.Context, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := FromCtx(ctx); ok {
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
	return WithCtx(ctx, id), nil
}
