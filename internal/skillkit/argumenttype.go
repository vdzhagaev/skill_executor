package skillkit

import (
	"fmt"
	"strconv"
	"unicode/utf8"

	"github.com/google/uuid"
)

type ArgumentType interface {
	Parse(raw string) (any, error)
	Validate(value any) error
}

type StringType struct {
	maxLen int
}

func NewStringType(maxLen int) StringType {
	return StringType{maxLen: maxLen}
}

func (t StringType) Parse(raw string) (any, error) {
	return raw, nil
}

func (t StringType) Validate(value any) error {
	s, ok := value.(string)
	if !ok {
		return fmt.Errorf("string type: got %T", value)
	}
	if n := utf8.RuneCountInString(s); t.maxLen > 0 && n > t.maxLen {
		return fmt.Errorf("%w: too long: %d characters, max %d", ErrValidation, n, t.maxLen)
	}
	return nil
}

type IntType struct {
	min *int
	max *int
}

func NewIntType(min *int, max *int) IntType {
	return IntType{min: min, max: max}
}

func (t IntType) Parse(raw string) (any, error) {
	n, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return nil, err
	}

	return int(n), err
}

func (t IntType) Validate(value any) error {
	n, ok := value.(int)

	if !ok {
		return fmt.Errorf("int type: got %T", value)
	}

	if t.min != nil && n < *t.min {
		return fmt.Errorf("%w: %d must be at least %d", ErrValidation, n, *t.min)
	}
	if t.max != nil && n > *t.max {
		return fmt.Errorf("%w: %d must be at most %d", ErrValidation, n, *t.max)
	}
	return nil
}

type UUIDType struct{}

func NewUUIDType() UUIDType {
	return UUIDType{}
}

func (t UUIDType) Parse(raw string) (any, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		// command.parse оборачивает это в ErrValidation → user-facing «неверный id»
		return nil, err
	}
	return id, nil
}

func (t UUIDType) Validate(value any) error {
	_, ok := value.(uuid.UUID)
	if !ok {
		return fmt.Errorf("uuid type: got %T", value)
	}
	return nil
}
