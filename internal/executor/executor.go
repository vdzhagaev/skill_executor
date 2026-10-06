package executor

import (
	"fmt"
)

type Skill interface {
	Name() string
	Execute(action string, args []string) (Response, error)
	Help() string
}

type Executor struct {
	skills map[string]Skill
}

func New() *Executor {
	return &Executor{
		skills: make(map[string]Skill),
	}
}

func (e *Executor) Run(skillName string, action string, args []string) (Response, error) {
	skill, ok := e.skills[skillName]
	if !ok {
		return nil, fmt.Errorf("Skill %s not found", skillName)
	}
	return skill.Execute(action, args)
}

func (e *Executor) Register(s Skill) {
	e.skills[s.Name()] = s
}
