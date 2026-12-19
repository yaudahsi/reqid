// Package reqid generates, validates, and propagates request IDs through
// context.Context.
//
// IDs can be generated as time-ordered UUIDv7 values or as random strings
// backed by crypto/rand. Every generator implements Generator and can inject an
// ID into a context without overwriting an existing one, or replace it.
//
// # Purpose and scope
//
// reqid is intended purely for observability: correlating log entries, tracing
// requests across services, and carrying a diagnostic request ID in a
// context.Context. Request IDs are not security tokens. They are not
// credentials and must not be used for authentication, authorization, or access
// control; knowing or guessing an ID must never grant access to anything.
//
// IDs are not tamper-proof. Clients can send syntactically valid values, and
// ValidateID checks format and canonical encoding only: it does not establish
// origin, authenticity, or integrity. Do not treat a valid ID as a trusted ID.
// If security guarantees are required, use a dedicated mechanism such as
// signed IDs (for example, an HMAC) outside this package.
//
// # Requirements
//
// This package requires Go 1.27.4 or newer, matching the go directive in
// go.mod. UUIDv7 generation uses the standard library uuid package.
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
// ValidateID checks only the format and canonical encoding of an ID. It does
// not prove that the ID is authentic, was issued by your system, or came from
// a trusted source: any client can send a syntactically valid ID. Request IDs
// exist for observability, logging, and request tracing only; they are not
// security tokens or authentication credentials and must never drive
// authorization or access-control decisions. Only propagate an incoming ID when
// it comes from a trusted proxy or internal service. At the public edge, prefer
// ReplaceID so clients cannot choose or collide request IDs. If authenticity is
// required, use signed IDs (for example, an HMAC) outside this package and a
// separate authentication mechanism.
//
// # Choosing a generator
//
// New and NewUUIDv7 return the same UUIDv7 generator. UUIDv7 values are sortable
// by creation time and use the canonical UUID string form.
//
// NewRandom uses crypto/rand and accepts options for size and encoding:
//
//	gen, err := reqid.NewRandom(
//		reqid.WithSize(reqid.Size32),
//		reqid.WithEncoding(reqid.EncodingHex),
//	)
//	if err != nil {
//		// ErrUnsupportedSize or ErrUnsupportedEncoding.
//	}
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
//		return reqid.WithCtx(ctx, id)
//	}
//
// # Function behavior
//
// New returns the default UUIDv7 generator. It is equivalent to NewUUIDv7.
//
// NewUUIDv7 returns a generator that creates version 7 UUIDs. GenerateID
// returns a new UUID string. ValidateID accepts only the canonical lowercase
// hyphenated 36-character UUID form, then checks that the version is 7 and the
// variant is RFC 4122. InjectID and ReplaceID follow the context rules
// described below.
//
// NewRandom returns a crypto/rand-backed generator configured by the given
// options. It returns a nil generator with ErrUnsupportedSize or
// ErrUnsupportedEncoding when an option value is not supported. GenerateID
// reads random bytes, encodes them, and can fail with ErrRandomReadFailed if
// the system random source fails. ValidateID checks that
// the ID has the exact length and canonical encoding produced by the configured
// size and encoding, and that it decodes to the configured number of bytes.
// Non-canonical forms are rejected.
//
// WithCtx returns a context carrying id. It returns ErrEmptyID and the original
// context unchanged when id is empty (or context.Background() when the input
// context is nil). FromCtx returns the stored non-empty ID and whether a value
// was found. A nil context is treated as context.Background by WithCtx and
// reports no ID from FromCtx.
//
// Generator.InjectID generates an ID and stores it only when ctx has no ID yet.
// When an ID is already present, InjectID returns the same context unchanged and
// does not call GenerateID. An existing ID is kept as-is without validation or
// authenticity checks. Generator.ReplaceID always generates a new ID and
// overwrites any existing one. On generation failure, ReplaceID returns the
// original context together with the error.
//
// Generator.ValidateID checks only the canonical format produced by a generator,
// not the origin or authenticity of the ID.
//
// WithSize sets the random generator byte size. Supported values are Size16,
// Size24, and Size32; other values make NewRandom fail with
// ErrUnsupportedSize. WithEncoding sets the output encoding. Supported values
// are EncodingBase64URL and EncodingHex; other values make NewRandom fail with
// ErrUnsupportedEncoding.
//
// The context key used to store the request ID is unexported. Read IDs only
// through FromCtx.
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
// WithCtx rejects an empty ID with ErrEmptyID and returns the original context
// unchanged (or context.Background() for a nil context). FromCtx treats an
// empty stored value as missing, so InjectID generates a new ID when the stored
// value is empty.
//
// InjectID does not validate an existing non-empty ID. Any non-empty value
// stored in the context, even an invalid one, is kept.
//
// ReplaceID does not modify the original context on error. It returns that
// context and the error, leaving any existing ID intact.
//
// Unsupported values passed to WithSize make NewRandom return
// ErrUnsupportedSize and no generator. Unsupported values passed to
// WithEncoding make NewRandom return ErrUnsupportedEncoding and no generator.
// When both options are unsupported, NewRandom reports ErrUnsupportedEncoding
// first.
//
// Random IDs encoded as hex are generated and validated in lowercase only;
// uppercase hexadecimal digits are rejected. Base64URL encoding is unpadded and
// uses the URL-safe alphabet. Padded values and non-canonical trailing bits
// fail validation.
//
// ValidateID across generators checks canonical format only. It does not prove
// authenticity or origin; callers must not trust incoming IDs from untrusted
// clients merely because ValidateID succeeds.
//
// UUIDv7 ValidateID reports ErrInvalidUUID when parsing fails or the string is
// not in the canonical lowercase hyphenated form, ErrInvalidUUIDVersion when
// the UUID version is not 7, and ErrInvalidUUIDVariant when the variant bits
// are not RFC 4122.
//
// Error.Error formats as "CODE: message" or "CODE: message: cause". Calling
// Error methods on a nil *Error is safe and reports "<nil>" from Error, nil
// from Unwrap, and false from Is.
//
// NewRandom applies options during construction. The returned generator does
// not mutate after construction, so it can be shared across goroutines. Custom
// Generator implementations are responsible for their own concurrency safety.
package reqid
