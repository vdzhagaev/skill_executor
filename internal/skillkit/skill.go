package skillkit

import (
	"errors"
	"fmt"
	"strings"
)

type Skill struct {
	name        string
	description string
	commands    map[string]Command // string = command ID (name)
}

var (
	ErrSkillEmptyName     = errors.New("skill name is required and can not be empty")
	ErrSkillCommandsEmpty = errors.New("skill must have at least one command")

	ErrSkillDuplicateCommand = func(commandName string) error { return fmt.Errorf("duplicate command %q", commandName) }
)

func NewSkill(name string, description string, commands ...Command) (Skill, error) {
	if strings.TrimSpace(name) == "" {
		return Skill{}, ErrSkillEmptyName
	}

	if len(commands) == 0 {
		return Skill{}, ErrSkillCommandsEmpty
	}

	seen := make(map[string]Command, len(commands))

	for _, cmd := range commands {
		if _, exists := seen[cmd.name]; exists {
			return Skill{}, ErrSkillDuplicateCommand(cmd.name)
		}

		seen[cmd.name] = cmd
	}

	return Skill{name: name, description: description, commands: seen}, nil
}

func (s Skill) Name() string {
	return s.name
}

func (s Skill) Description() string {
	return s.description
}

func (s Skill) Commands() []Command {
	commands := make([]Command, 0, len(s.commands))

	for _, cmd := range s.commands {
		commands = append(commands, cmd)
	}

	return commands
}

func (s Skill) Command(name string) (Command, bool) {
	cmd, ok := s.commands[name]

	return cmd, ok
}
