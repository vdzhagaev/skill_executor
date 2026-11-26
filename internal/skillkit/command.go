package skillkit

import (
	"errors"
	"fmt"
	"strings"
)

type Command struct {
	name           string
	description    string
	arguments      map[string]Argument // string = argument ID (name)
	argumentsOrder []string
	handler        Handler
}

var (
	ErrCommandEmptyName         = errors.New("command name is required and can not be empty")
	ErrCommandEmptyHandler      = errors.New("command handler is required")
	ErrCommandDublicateArgument = func(argName string) error { return fmt.Errorf("duplicate argument %q", argName) }
)

func NewCommand(name string, description string, arguments []Argument, handler Handler) (Command, error) {
	if strings.TrimSpace(name) == "" {
		return Command{}, ErrCommandEmptyName
	}

	if handler == nil {
		return Command{}, ErrCommandEmptyHandler
	}

	seen := make(map[string]Argument, len(arguments))
	order := make([]string, 0, len(arguments))

	for _, arg := range arguments {
		if _, exists := seen[arg.name]; exists {
			return Command{}, ErrCommandDublicateArgument(arg.name)
		}

		seen[arg.name] = arg
		order = append(order, arg.name)
	}

	return Command{
		name:           name,
		description:    description,
		arguments:      seen,
		argumentsOrder: order,
		handler:        handler,
	}, nil
}

func (c Command) Name() string {
	return c.name
}

func (c Command) Description() string {
	return c.description
}

func (c Command) Arguments() []Argument {
	arguments := make([]Argument, 0, len(c.arguments))

	for _, argName := range c.argumentsOrder {
		arg := c.arguments[argName]
		arguments = append(arguments, arg)
	}

	return arguments
}

func (c Command) Argument(name string) (Argument, bool) {
	arg, ok := c.arguments[name]

	return arg, ok
}

func (c Command) validateArgs(args map[string]string) error {
	for name, arg := range c.arguments {
		if _, exists := args[name]; !exists && arg.Required() {
			return fmt.Errorf("%w: argument %q is required", ErrValidation, name)
		}
	}
	return nil
}

func (c Command) parse(args map[string]string) (map[string]any, error) {
	output := make(map[string]any, len(args))
	for k, v := range args {
		arg, ok := c.Argument(k)
		if !ok {
			return nil, fmt.Errorf("%w: unknown argument %q in command %q", ErrValidation, k, c.name)
		}
		parsed, err := arg.argumentType.Parse(v)
		if err != nil {
			return nil, fmt.Errorf("%w: argument %q: %w", ErrValidation, k, err)
		}
		err = arg.argumentType.Validate(parsed)
		if err != nil {
			return nil, err
		}
		output[k] = parsed
	}
	return output, nil
}

func (c Command) bind(args map[string]string) (Input, error) {
	err := c.validateArgs(args)
	if err != nil {
		return nil, err
	}

	parsed, err := c.parse(args)
	if err != nil {
		return nil, err
	}

	return NewMapInput(parsed), nil
}
