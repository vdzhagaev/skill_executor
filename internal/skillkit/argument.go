package skillkit

import (
	"errors"
	"strings"
)

type Argument struct {
	name         string
	description  string
	required     bool
	argumentType ArgumentType
}

var (
	ErrArgumentEmptyName   = errors.New("argument name is required and can not be empty")
	ErrArgumentMissingType = errors.New("argument type is required")
)

func NewArgument(name string, description string, required bool, argumentType ArgumentType) (Argument, error) {
	if strings.TrimSpace(name) == "" {
		return Argument{}, ErrArgumentEmptyName
	}
	if argumentType == nil {
		return Argument{}, ErrArgumentMissingType
	}

	return Argument{
		name:         name,
		description:  description,
		required:     required,
		argumentType: argumentType,
	}, nil
}

func (a Argument) Name() string        { return a.name }
func (a Argument) Description() string { return a.description }
func (a Argument) Required() bool      { return a.required }
