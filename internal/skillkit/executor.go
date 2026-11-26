package skillkit

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Executor struct {
	skills map[string]Skill
}

var (
	ErrExecutorSkillNotFound   = func(skillName string) error { return fmt.Errorf("skill %s not found", skillName) }
	ErrExecutorCommandNotFound = func(cmdName string) error { return fmt.Errorf("command %s not found", cmdName) }
)

func NewExecutor() *Executor {
	return &Executor{
		skills: make(map[string]Skill),
	}
}

func (e *Executor) Execute(ctx context.Context, userID uuid.UUID, skillName string, cmdName string, args map[string]string) (Response, error) {
	// TODO: validation err to response

	skill, ok := e.skills[skillName]
	if !ok {
		return nil, ErrExecutorSkillNotFound(skillName)
	}

	command, ok := skill.Command(cmdName)
	if !ok {
		return nil, ErrExecutorCommandNotFound(cmdName)
	}

	input, err := command.bind(args)
	if err != nil {
		return nil, err
	}

	return command.handler(ctx, userID, input)
}

func (e *Executor) Register(s Skill) {
	e.skills[s.Name()] = s
}

func (e *Executor) Skill(name string) (Skill, bool) {
	skill, ok := e.skills[name]
	return skill, ok
}

func (e *Executor) Skills() []Skill {
	skills := make([]Skill, 0, len(e.skills))

	for _, skill := range e.skills {
		skills = append(skills, skill)
	}

	return skills
}
