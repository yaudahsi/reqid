package uuidv7

import (
	"context"
	"time"
	"uuid"

	"github.com/yaudahsi/reqid/internal/ctxid"
	"github.com/yaudahsi/reqid/internal/reqiderr"
)

type GeneratorUUIDV7 struct {
	//
}

// func NewGenerator() *GeneratorUUIDV7 {
// 	return &GeneratorUUIDV7{}
// }

func (GeneratorUUIDV7) GenerateID() (string, error) {
	return uuid.NewV7().String(), nil
}

func (g GeneratorUUIDV7) InjectID(ctx context.Context) (context.Context, error) {
	return ctxid.Inject(ctx, g)
}

func (g GeneratorUUIDV7) ReplaceID(ctx context.Context) (context.Context, error) {
	return ctxid.Replace(ctx, g)
}

func (GeneratorUUIDV7) ValidateID(id string) error {
	idParse, err := uuid.Parse(id)
	if err != nil {
		return reqiderr.Wrap(reqiderr.ErrInvalidUUID, err)
	}
	if version(idParse) != 7 {
		return reqiderr.ErrInvalidUUIDVersion
	}
	if !isValidVariantOfV7(idParse) {
		return reqiderr.ErrInvalidUUIDVariant
	}
	return nil
}

func V7Time(u uuid.UUID) (time.Time, bool) {
	if version(u) != 7 || !isValidVariantOfV7(u) {
		return time.Time{}, false
	}
	ms := int64(u[0])<<40 |
		int64(u[1])<<32 |
		int64(u[2])<<24 |
		int64(u[3])<<16 |
		int64(u[4])<<8 |
		int64(u[5])
	return time.UnixMilli(ms).UTC(), true
}

func version(u uuid.UUID) int {
	return int(u[6] >> 4)
}

func isValidVariantOfV7(u uuid.UUID) bool {
	return (u[8] & 0xc0) == 0x80
}
