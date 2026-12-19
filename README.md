# reqid

Generate, validate, and propagate unique request IDs through `context.Context`.

IDs can be generated as time-ordered UUIDv7 values or as random strings backed by `crypto/rand`. Every generator implements `Generator` and can inject an ID into a context without overwriting an existing one, or replace it.

## Purpose and scope

`reqid` exists purely for **observability**: correlating log lines, tracing requests across services, and carrying a diagnostic request ID in `context.Context`. Request IDs are diagnostic metadata, **not security tokens**. They are not credentials and must not be used for authentication, authorization, or access control. Knowing or guessing an ID must never grant access to anything.

- **Not tamper-proof.** Clients can supply syntactically valid IDs. Treat inbound IDs as untrusted unless they arrive from a trusted proxy or internal service (see [Propagating an incoming request ID](#propagating-an-incoming-request-id)).
- **Valid does not mean trusted.** `ValidateID` checks format and canonical encoding only; it does not verify origin, authenticity, or integrity.
- **Need security guarantees?** Use a dedicated mechanism such as signed IDs (for example, an HMAC) outside this library.

## Requirements

- **Go 1.27.4 or newer.** The module declares `go 1.27.4` in `go.mod` and uses the standard library `uuid` package for UUIDv7 support.

## Installation

```sh
go get github.com/yaudahsi/reqid
```

## Quick start

```go
package main

import (
	"context"
	"fmt"

	"github.com/yaudahsi/reqid"
)

func main() {
	gen := reqid.New()

	ctx, err := gen.InjectID(context.Background())
	if err != nil {
		panic(err)
	}

	id, ok := reqid.FromCtx(ctx)
	fmt.Println(id, ok)
}
```

## Use cases

### HTTP middleware

`reqid` does not include HTTP middleware or read incoming headers on its own. Build the middleware for your server with the provided helpers:

```go
func RequestID(gen reqid.Generator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, err := gen.InjectID(r.Context())
		if err != nil {
			http.Error(w, "failed to create request ID", http.StatusInternalServerError)
			return
		}

		id, _ := reqid.FromCtx(ctx)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

Read the ID later in the handler chain:

```go
id, ok := reqid.FromCtx(r.Context())
if !ok {
	// No request ID is stored in this context.
}
```

### Propagating an incoming request ID

Validate an incoming header before storing it. `InjectID` then keeps that ID and skips generation:

```go
incoming := r.Header.Get("X-Request-ID")
if incoming != "" && gen.ValidateID(incoming) == nil {
	ctxWithID, err := reqid.WithCtx(r.Context(), incoming)
	if err == nil {
		r = r.WithContext(ctxWithID)
	}
}

ctx, err := gen.InjectID(r.Context())
```

This keeps untrusted headers out of the context while allowing trusted upstream services to pass their IDs through.

`ValidateID` checks only the format and canonical encoding of an ID. It does not prove that the ID is authentic, was issued by your system, or came from a trusted source. Any client can send a syntactically valid ID. Request IDs are for observability, logging, and request tracing only; they are not security tokens or authentication credentials, and must never be used for authorization or access control.

Only propagate an incoming ID when it comes from a trusted proxy or internal service. At the public edge, prefer `gen.ReplaceID(r.Context())` so clients cannot choose or collide request IDs. If authenticity is required, use signed IDs (for example, an HMAC) outside this library and a separate authentication mechanism.

### Using UUIDv7

`New` and `NewUUIDv7` return the same UUIDv7 generator. UUIDv7 values are sortable by creation time and use the canonical UUID string form.

```go
gen := reqid.NewUUIDv7()
```

### Using random IDs

`NewRandom` uses `crypto/rand` and accepts options for size and encoding:

```go
gen, err := reqid.NewRandom(
	reqid.WithSize(reqid.Size32),
	reqid.WithEncoding(reqid.EncodingHex),
)
if err != nil {
	// ErrUnsupportedSize or ErrUnsupportedEncoding.
}
```

Defaults are `Size16` and `EncodingBase64URL`, which produce 22-character IDs.

Supported sizes:

| Constant | Bytes | Hex length | Base64URL length |
| --- | --- | --- | --- |
| `Size16` | 16 | 32 | 22 |
| `Size24` | 24 | 48 | 32 |
| `Size32` | 32 | 64 | 43 |

Supported encodings:

- `EncodingBase64URL`: unpadded base64url, suitable for headers and URLs.
- `EncodingHex`: lowercase hexadecimal.

### Writing a custom generator

Implement `Generator` to use another ID format, such as IDs issued by an external system:

```go
type prefixGenerator struct{}

func (prefixGenerator) GenerateID() (string, error) {
	return "req-" + time.Now().UTC().Format("20060102150405.000000000"), nil
}

func (g prefixGenerator) ValidateID(id string) error {
	if !strings.HasPrefix(id, "req-") {
		return reqid.ErrInvalidID
	}
	return nil
}

func (g prefixGenerator) InjectID(ctx context.Context) (context.Context, error) {
	if _, ok := reqid.FromCtx(ctx); ok {
		return ctx, nil
	}
	return g.ReplaceID(ctx)
}

func (g prefixGenerator) ReplaceID(ctx context.Context) (context.Context, error) {
	id, err := g.GenerateID()
	if err != nil {
		return ctx, err
	}
	return reqid.WithCtx(ctx, id)
}
```

## Function behavior

### `New` and `NewUUIDv7`

Return a generator that creates version 7 UUID strings. `ValidateID` accepts only the canonical lowercase hyphenated 36-character UUID form, then checks that the version is 7 and the variant is RFC 4122. `InjectID` and `ReplaceID` follow the context rules below.

### `NewRandom`

Returns a `crypto/rand`-backed generator configured by the given `RandomOption` values. It returns `ErrUnsupportedSize` or `ErrUnsupportedEncoding` together with a nil generator when an option value is not supported.

`GenerateID` reads random bytes, encodes them, and can return `ErrRandomReadFailed` if the system random source fails.

`ValidateID` checks that the ID has the exact length and canonical encoding produced by the configured size and encoding, and that it decodes to the configured number of bytes. Non-canonical forms are rejected.

### `WithSize` and `WithEncoding`

`WithSize` sets the random generator byte size. Supported values are `Size16`, `Size24`, and `Size32`; other values make `NewRandom` return `ErrUnsupportedSize`.

`WithEncoding` sets the output encoding. Supported values are `EncodingBase64URL` and `EncodingHex`; other values make `NewRandom` return `ErrUnsupportedEncoding`.

### `WithCtx` and `FromCtx`

`WithCtx` returns a context carrying the given ID and an error. Passing an empty ID returns `ErrEmptyID` together with the original context unchanged (or `context.Background()` when the input context is nil). A nil context is replaced with `context.Background()`.

`FromCtx` returns the stored ID and whether a non-empty value was found. A nil context or an empty stored value reports no ID. Read IDs only through `FromCtx`; the context key is unexported.

### `Generator` methods

`GenerateID` returns a new request ID.

`ValidateID` reports whether an ID is in the canonical format produced by the generator. It validates format only, not the origin or authenticity of the ID.

`InjectID` generates an ID and stores it only when the context has no ID yet. When an ID is already present, it returns the same context unchanged and does not call `GenerateID`. An existing ID is kept as-is without validation or authenticity checks.

`ReplaceID` always generates a new ID and overwrites any existing one. If generation fails, it returns the original context together with the error.

## Errors

Generator methods return `*Error` values for coded failures. Each `Error` has a `Code`, a `Message`, and an optional `Cause`.

Use `errors.Is` with the sentinel errors:

| Error | Code | Meaning |
| --- | --- | --- |
| `ErrInvalidID` | `CodeInvalidID` | ID does not match the generator format |
| `ErrInvalidUUID` | `CodeInvalidUUID` | String is not a valid UUID |
| `ErrInvalidUUIDVersion` | `CodeInvalidUUIDVersion` | UUID version is not 7 |
| `ErrInvalidUUIDVariant` | `CodeInvalidUUIDVariant` | UUID variant is not RFC 4122 |
| `ErrInvalidConfig` | `CodeInvalidConfig` | Generator configuration is unusable |
| `ErrUnsupportedSize` | `CodeUnsupportedSize` | Byte size is unsupported |
| `ErrUnsupportedEncoding` | `CodeUnsupportedEncoding` | Output encoding is unsupported |
| `ErrRandomReadFailed` | `CodeRandomReadFailed` | Reading `crypto/rand` failed |
| `ErrEmptyID` | `CodeEmptyID` | An empty ID cannot be stored in a context |
| - | `CodeUnknown` | Wraps an error that is not a `reqid` error |

Use `errors.As` to read the code:

```go
var coded *reqid.Error
if errors.As(err, &coded) {
	fmt.Println(coded.Code, coded.Message)
}
```

`Error.Is` compares codes, so `errors.Is(err, reqid.ErrInvalidID)` matches any `Error` with `CodeInvalidID`, even when its message or cause differs. `Error.Unwrap` returns the `Cause`.

`Error.Error` formats as `CODE: message` or `CODE: message: cause`. Calling methods on a nil `*Error` is safe: `Error` returns `"<nil>"`, `Unwrap` returns nil, and `Is` returns false.

## Notes and hidden behavior

- `WithCtx` rejects an empty ID with `ErrEmptyID` and returns the original context unchanged (or `context.Background()` for a nil context). `FromCtx` treats an empty stored value as missing, so `InjectID` generates a new ID when the stored value is empty.
- `InjectID` does not validate an existing non-empty ID. Any non-empty value stored in the context, even an invalid one, is kept.
- `ReplaceID` does not modify the original context on error. It returns that context and the error, leaving any existing ID intact.
- Unsupported values passed to `WithSize` make `NewRandom` return `ErrUnsupportedSize` and no generator.
- Unsupported values passed to `WithEncoding` make `NewRandom` return `ErrUnsupportedEncoding` and no generator.
- When both options are unsupported, `NewRandom` reports `ErrUnsupportedEncoding` first.
- Hex IDs are generated and validated in lowercase only; uppercase hexadecimal digits are rejected.
- Base64URL encoding is unpadded and uses the URL-safe alphabet. Padded values and non-canonical trailing bits fail validation.
- UUIDv7 `ValidateID` reports `ErrInvalidUUID` when parsing fails or the string is not in the canonical lowercase hyphenated form, `ErrInvalidUUIDVersion` when the version is not 7, and `ErrInvalidUUIDVariant` when the variant bits are not RFC 4122.
- `NewRandom` applies options during construction. The returned generator does not mutate afterward, so it can be shared across goroutines. Custom `Generator` implementations are responsible for their own concurrency safety.

## Testing

Run the full test suite from the repository root:

```sh
go test ./...
```

Run tests with the race detector and disable the test cache:

```sh
go test ./... -race -count=1
```

Check statement coverage:

```sh
go test ./... -cover
```

Run a single test:

```sh
go test -run TestRandomGenerator ./...
```

Run benchmarks:

```sh
go test ./... -bench=. -benchmem
```
