// Package reqid generates, validates, and propagates request IDs through
// context.Context.
//
// IDs can be generated as time-ordered UUIDv7 values or as random strings
// backed by crypto/rand. Every generator implements Generator and can inject an
// ID into a context without overwriting an existing one, or replace it.
//
// # Simple use
//
// Generate an ID, store it in a context, and read it back later:
//
//	gen := reqid.New()
//
//	ctx, err := gen.InjectID(context.Background())
//	if err != nil {
//		return err
//	}
//	id, ok := reqid.FromCtx(ctx)
//
// A typical net/http middleware looks like this:
//
//	func RequestID(gen reqid.Generator, next http.Handler) http.Handler {
//		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//			ctx, err := gen.InjectID(r.Context())
//			if err != nil {
//				http.Error(w, "failed to create request ID", http.StatusInternalServerError)
//				return
//			}
//			id, _ := reqid.FromCtx(ctx)
//			w.Header().Set("X-Request-ID", id)
//			next.ServeHTTP(w, r.WithContext(ctx))
//		})
//	}
//
// Package reqid does not include HTTP middleware or read incoming headers on
// its own. Build the middleware for your server with the helpers below.
//
// # Using incoming request IDs
//
// To propagate an ID from a client, validate the incoming value before storing
// it. InjectID then keeps that ID and skips generation:
//
//	incoming := r.Header.Get("X-Request-ID")
//	if incoming != "" && gen.ValidateID(incoming) == nil {
//		ctxWithID, err := reqid.WithCtx(r.Context(), incoming)
//		if err == nil {
//			r = r.WithContext(ctxWithID)
//		}
//	}
//	ctx, err := gen.InjectID(r.Context())
//
// This keeps untrusted headers out of the context while still allowing trusted
// upstream services to pass their IDs through.
//
// # Choosing a generator
//
// New and NewUUIDv7 return the same UUIDv7 generator. UUIDv7 values are sortable
// by creation time and use the canonical UUID string form.
//
// NewRandom uses crypto/rand and accepts options for size and encoding:
//
//	gen := reqid.NewRandom(
//		reqid.WithSize(reqid.Size32),
//		reqid.WithEncoding(reqid.EncodingHex),
//	)
//
// The random generator defaults to Size16 and EncodingBase64URL.
//
// # Custom generators
//
// Implement Generator to plug in another ID format, such as IDs issued by an
// external system or database sequence:
//
//	type prefixGenerator struct{}
//
//	func (prefixGenerator) GenerateID() (string, error) {
//		return "req-" + time.Now().UTC().Format("20060102150405.000000000"), nil
//	}
//
//	func (g prefixGenerator) ValidateID(id string) error {
//		if !strings.HasPrefix(id, "req-") {
//			return reqid.ErrInvalidID
//		}
//		return nil
//	}
//
//	func (g prefixGenerator) InjectID(ctx context.Context) (context.Context, error) {
//		if _, ok := reqid.FromCtx(ctx); ok {
//			return ctx, nil
//		}
//		return g.ReplaceID(ctx)
//	}
//
//	func (g prefixGenerator) ReplaceID(ctx context.Context) (context.Context, error) {
//		id, err := g.GenerateID()
//		if err != nil {
//			return ctx, err
//		}
//		return reqid.WithCtx(ctx, id), nil
//	}
//
// # Function behavior
//
// New returns the default UUIDv7 generator. It is equivalent to NewUUIDv7.
//
// NewUUIDv7 returns a generator that creates version 7 UUIDs. GenerateID
// returns a new UUID string. ValidateID parses the string as a UUID, checks that
// the version is 7, and checks that the variant is RFC 4122. InjectID and
// ReplaceID follow the context rules described below.
//
// NewRandom returns a crypto/rand-backed generator configured by the given
// options. GenerateID reads random bytes, encodes them, and can fail with
// ErrRandomReadFailed if the system random source fails. ValidateID checks that
// the ID has the exact encoded length for the configured size and encoding and
// that it decodes to the configured number of bytes.
//
// WithCtx returns a context carrying id. It returns ErrEmptyID and a nil context
// when id is empty. FromCtx returns the stored non-empty ID and whether a value
// was found. A nil context is treated as context.Background by WithCtx and
// reports no ID from FromCtx.
//
// Generator.InjectID generates an ID and stores it only when ctx has no ID yet.
// When an ID is already present, InjectID returns the same context unchanged and
// does not call GenerateID. Generator.ReplaceID always generates a new ID and
// overwrites any existing one. On generation failure, ReplaceID returns the
// original context together with the error.
//
// WithSize sets the random generator byte size. Supported values are Size16,
// Size24, and Size32. WithEncoding sets the output encoding. Supported values
// are EncodingBase64URL and EncodingHex.
//
// Key is the context key used to store the request ID. FromCtx and WithCtx use
// it internally, and callers can read it with ctx.Value(reqid.Key).
//
// # Errors
//
// Generator methods return *Error values for coded failures. Use errors.Is with
// the sentinel errors (ErrInvalidID, ErrInvalidUUID, ErrInvalidUUIDVersion,
// ErrInvalidUUIDVariant, ErrInvalidConfig, ErrUnsupportedSize,
// ErrUnsupportedEncoding, ErrRandomReadFailed, ErrEmptyID) or errors.As into a *Error to
// read the ErrorCode.
//
// Every Error has a Code, a Message, and an optional Cause. Error.Is compares
// codes, so errors.Is(err, ErrInvalidID) matches any Error with
// CodeInvalidID even when its message or cause differs. Error.Unwrap returns
// the Cause for inspection by errors.Is and errors.As.
//
// # Notes and hidden behavior
//
// WithCtx rejects an empty ID with ErrEmptyID and returns a nil context. FromCtx
// treats an empty stored value as missing, so InjectID generates a new ID when
// the stored value is empty.
//
// InjectID does not validate an existing non-empty ID. Any non-empty value
// stored in the context, even an invalid one, is kept.
//
// ReplaceID does not modify the original context on error. It returns that
// context and the error, leaving any existing ID intact.
//
// Unsupported values passed to WithSize fall back to the default Size16.
// Unsupported values passed to WithEncoding fall back to EncodingBase64URL.
// Invalid options do not cause an error.
//
// Random IDs encoded as hex are generated in lowercase, but ValidateID uses
// hex.DecodeString and therefore accepts uppercase hexadecimal digits too.
// Base64URL encoding is unpadded and uses the URL-safe alphabet.
//
// UUIDv7 ValidateID reports ErrInvalidUUID when parsing fails,
// ErrInvalidUUIDVersion when the UUID version is not 7, and
// ErrInvalidUUIDVariant when the variant bits are not RFC 4122.
//
// Error.Error formats as "CODE: message" or "CODE: message: cause". Calling
// Error methods on a nil *Error is safe and reports "<nil>" from Error, nil
// from Unwrap, and false from Is.
//
// NewRandom applies options during construction. The returned generator does
// not mutate after construction, so it can be shared across goroutines. Custom
// Generator implementations are responsible for their own concurrency safety.
package reqid
