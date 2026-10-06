package noteskill

import (
	"fmt"
	"strconv"

	"skill_executor/internal/executor"
)

type Saver interface {
	Save(note Note) error
}
type AddHandler struct {
	saver Saver
}

func NewAddHandler(saver Saver) *AddHandler {
	return &AddHandler{
		saver: saver,
	}
}

func (ah AddHandler) Handle(args []string) (executor.Response, error) {
	if len(args) == 0 || args[0] == "" {
		return executor.DetailResponse{}, fmt.Errorf("title is required")
	}

	title := args[0]
	var desc string
	if len(args) > 1 {
		desc = args[1]
	}

	note, err := NewNote(title, desc)
	if err != nil {
		return executor.DetailResponse{}, err
	}

	err = ah.saver.Save(note)
	if err != nil {
		return executor.DetailResponse{}, err
	}
	return executor.DetailResponse{
		Fields: []executor.Field{
			{Label: "ID", Value: note.ID()},
			{Label: "Title", Value: note.Title},
			{Label: "Description", Value: note.Description},
			{Label: "CreatedAt", Value: note.CreatedAt.Format("2006-01-02")},
		},
	}, nil
}

const (
	MinQuerierLimit uint = 5
	MaxQuerierLimit uint = 100
)

type Querier interface {
	Query(offset uint, limit uint) []Note
}

type ListHandler struct {
	querier Querier
}

func NewListHandler(querier Querier) ListHandler {
	return ListHandler{
		querier: querier,
	}
}

func (lh ListHandler) Handle(args []string) (executor.Response, error) {
	var limit uint
	if len(args) == 0 {
		limit = MinQuerierLimit
	} else {

		limit64, err := strconv.ParseUint(args[0], 10, 32)
		if err != nil {
			return nil, err
		}

		limit = min(max(uint(limit64), MinQuerierLimit), MaxQuerierLimit)
	}

	var offset uint
	if len(args) > 1 {
		offset64, err := strconv.ParseUint(args[1], 10, 32)
		if err != nil {
			return nil, err
		}
		offset = uint(offset64)
	}
	notes := lh.querier.Query(offset, uint(limit))

	items := make([]executor.Item, len(notes))

	for i, n := range notes {
		items[i] = executor.Item{ID: n.ID(), Label: n.Label()}
	}

	return executor.ItemsResponse{
		Items: items,
	}, nil
}

type Getter interface {
	GetByID(id string) (Note, error)
}

type EditHandler struct {
	getter Getter
	saver  Saver
}

func NewEditHandler(saver Saver, getter Getter) *EditHandler {
	return &EditHandler{saver: saver, getter: getter}
}

func (eh *EditHandler) Handle(args []string) (executor.Response, error) {
	if len(args) == 0 || args[0] == "" {
		return executor.DetailResponse{}, fmt.Errorf("id is required")
	}

	id := args[0]
	// TODO: заменить "--" на декларативную спеку параметров в Command.
	var title *string
	if len(args) > 1 && args[1] != "--" {
		title = &args[1]
	}
	var desc *string

	if len(args) > 2 && args[2] != "--" {
		desc = &args[2]
	}

	note, err := eh.getter.GetByID(id)
	if err != nil {
		return executor.DetailResponse{}, err
	}

	if title != nil {
		if *title == "" {
			return executor.DetailResponse{}, fmt.Errorf("title can not be empty")
		}
		note.Title = *title
	}

	if desc != nil {
		note.Description = *desc
	}

	err = eh.saver.Save(note)
	if err != nil {
		return executor.DetailResponse{}, err
	}
	return executor.DetailResponse{
		Fields: []executor.Field{
			{Label: "ID", Value: note.ID()},
			{Label: "Title", Value: note.Title},
			{Label: "Description", Value: note.Description},
			{Label: "CreatedAt", Value: note.CreatedAt.Format("2006-01-02")},
		},
	}, nil
}
