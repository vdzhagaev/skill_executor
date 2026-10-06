package noteskill

import (
	"fmt"
	"strings"

	"skill_executor/internal/executor"
)

type Handler interface {
	Handle(args []string) (executor.Response, error)
}

type NoteSkill struct {
	name     string
	handlers map[string]Handler
}

func New(name string) *NoteSkill {
	return &NoteSkill{
		name:     name,
		handlers: make(map[string]Handler),
	}
}

type NoteStore interface {
	Saver
	Querier
	Getter
}

func Default(store NoteStore) *NoteSkill {
	ns := New("noter")
	addHandler := NewAddHandler(store)
	ns.RegisterHandler("add", addHandler)
	ns.RegisterHandler("a", addHandler)

	listHandler := NewListHandler(store)
	ns.RegisterHandler("list", listHandler)
	ns.RegisterHandler("l", listHandler)

	editHandler := NewEditHandler(store, store)
	ns.RegisterHandler("edit", editHandler)
	ns.RegisterHandler("e", editHandler)
	return ns
}

func (ns *NoteSkill) Name() string {
	return ns.name
}

func (ns *NoteSkill) RegisterHandler(action string, handler Handler) {
	ns.handlers[action] = handler
}

func (ns *NoteSkill) RemoveHandler(action string) {
	delete(ns.handlers, action)
}

func (ns *NoteSkill) Execute(action string, args []string) (executor.Response, error) {
	handler, ok := ns.handlers[action]
	if !ok {
		return nil, fmt.Errorf("Handler %s not found", action)
	}
	return handler.Handle(args)
}

func (ns *NoteSkill) Help() string {
	actions := make([]string, 0, len(ns.handlers)+1)
	actions = append(actions, "Available commands:")
	for h := range ns.handlers {
		actions = append(actions, h)
	}
	return strings.Join(actions, "\n")
}
