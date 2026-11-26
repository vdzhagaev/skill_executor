package skillkit

import (
	"context"

	"github.com/google/uuid"
)

type Input interface {
	String(name string) (string, bool)
	Int(name string) (int, bool)
	Bool(name string) (bool, bool)
	UUID(name string) (uuid.UUID, bool)
}

type MapInput struct {
	values map[string]any
}

func NewMapInput(values map[string]any) MapInput {
	return MapInput{
		values: values,
	}
}

func (i MapInput) String(name string) (string, bool) {
	value, ok := i.values[name].(string)
	return value, ok
}

func (i MapInput) Int(name string) (int, bool) {
	value, ok := i.values[name].(int)
	return value, ok
}

func (i MapInput) Bool(name string) (bool, bool) {
	value, ok := i.values[name].(bool)
	return value, ok
}

func (i MapInput) UUID(name string) (uuid.UUID, bool) {
	value, ok := i.values[name].(uuid.UUID)
	return value, ok
}

type Handler func(ctx context.Context, userID uuid.UUID, input Input) (Response, error)
