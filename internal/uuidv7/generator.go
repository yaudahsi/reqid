package uuidv7

import (
	"errors"
	"time"
	"uuid"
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

func (GeneratorUUIDV7) ValidateID(id string) error {
	idParse, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	if _, ok := V7Time(idParse); !ok {
		return errors.New("invalid id")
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
