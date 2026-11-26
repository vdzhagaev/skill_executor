package note

import (
	"context"
	"fmt"

	"skill_executor/internal/skillkit"

	"github.com/google/uuid"
)

type Saver interface {
	Save(ctx context.Context, note Note) error
}

var ErrMissingOrInvalidArg = func(argName string) error { return fmt.Errorf("missing or invalid argument: %s", argName) }

func noteDetailResponse(note Note, actions []skillkit.Action) skillkit.Response {
	return skillkit.DetailResponse{
		Fields: []skillkit.Field{
			{Label: "ID", Value: note.ID().String()},
			{Label: "Title", Value: note.Label()},
			{Label: "Description", Value: note.Description},
			{Label: "CreatedAt", Value: note.createdAt.Format("2006-01-02")},
		},
		// TODO: get skill name and commandname from current skill, args and collect too
		ActionList: actions,
	}
}

func NewAddHandler(saver Saver, actionsFabric func(id uuid.UUID) []skillkit.Action) skillkit.Handler {
	return func(ctx context.Context, userID uuid.UUID, input skillkit.Input) (skillkit.Response, error) {
		title, ok := input.String("title")
		if !ok {
			return nil, ErrMissingOrInvalidArg("title")
		}

		desc, ok := input.String("description")

		if !ok {
			desc = ""
		}

		note, err := NewNote(userID, title, desc)
		if err != nil {
			return nil, err
		}

		err = saver.Save(ctx, *note)
		if err != nil {
			return nil, err
		}
		return noteDetailResponse(*note, actionsFabric(note.ID())), nil
	}
}

const (
	MinQuerierLimit int = 5
	MaxQuerierLimit int = 100
)

type Querier interface {
	Query(ctx context.Context, userID uuid.UUID, offset int, limit int) ([]Note, int, error)
}

func NewListHandler(querier Querier, listActions func(offset int, limit int, total int) []skillkit.Action, itemActions func(id uuid.UUID) []skillkit.Action) skillkit.Handler {
	return func(ctx context.Context, userID uuid.UUID, input skillkit.Input) (skillkit.Response, error) {
		limit, ok := input.Int("limit")

		if !ok {
			limit = int(MinQuerierLimit)
		} else {
			limit = min(max(limit, MinQuerierLimit), MaxQuerierLimit)
		}

		offset, ok := input.Int("offset")
		if !ok {
			offset = 0
		}

		notes, total, err := querier.Query(ctx, userID, offset, limit)
		if err != nil {
			return nil, err // TODO: process error
		}

		items := make([]skillkit.Item, len(notes))

		for i, n := range notes {
			items[i] = skillkit.Item{ID: n.ID().String(), Label: n.Label(), ActionList: itemActions(n.ID())}
		}

		return skillkit.ItemsResponse{
			Items:      items,
			ActionList: listActions(offset, limit, total),
		}, nil
	}
}

type Getter interface {
	GetByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (Note, error)
}

func NewEditHandler(saver Saver, getter Getter, actionsFabric func(id uuid.UUID) []skillkit.Action) skillkit.Handler {
	return func(ctx context.Context, userID uuid.UUID, input skillkit.Input) (skillkit.Response, error) {
		id, ok := input.UUID("id")
		if !ok {
			return nil, fmt.Errorf("id is required")
		}

		var title *string
		if t, ok := input.String("title"); ok {
			title = &t
		}
		var desc *string

		if d, ok := input.String("description"); ok {
			desc = &d
		}

		note, err := getter.GetByID(ctx, userID, id)
		if err != nil {
			return nil, err
		}

		if title != nil {
			if err = note.SetTitle(*title); err != nil {
				return nil, err
			}
		}

		if desc != nil {
			note.Description = *desc
		}

		err = saver.Save(ctx, note)
		if err != nil {
			return nil, err
		}
		return noteDetailResponse(note, actionsFabric(note.ID())), nil
	}
}

type Remover interface {
	Remove(ctx context.Context, userID uuid.UUID, id uuid.UUID) (bool, error)
}

func NewRemoveHandler(remover Remover, querier Querier, listActions func(offset int, limit int, total int) []skillkit.Action, noteActionsFabric func(id uuid.UUID) []skillkit.Action) skillkit.Handler {
	return func(ctx context.Context, userID uuid.UUID, input skillkit.Input) (skillkit.Response, error) {
		id, ok := input.UUID("id")
		if !ok {
			return nil, fmt.Errorf("id is required")
		}

		removed, err := remover.Remove(ctx, userID, id)
		if err != nil {
			return nil, err
		}

		message := "Заметка не найдена или уже удалена"
		if removed {
			message = "Заметка удалена"
		}

		limit := MinQuerierLimit

		offset := 0

		notes, total, err := querier.Query(ctx, userID, offset, limit)
		if err != nil {
			return nil, err // TODO: process error
		}

		items := make([]skillkit.Item, len(notes))

		for i, n := range notes {
			items[i] = skillkit.Item{ID: n.ID().String(), Label: n.Label(), ActionList: noteActionsFabric(n.ID())}
		}

		return skillkit.ItemsResponse{
			Items:      items,
			ActionList: listActions(offset, limit, total),
			NoticeText: message,
		}, nil
	}
}
