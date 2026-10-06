package noteskill

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Note struct {
	id          uuid.UUID
	title       string
	Description string
	CreatedAt   time.Time
}

func (n *Note) ID() string {
	return n.id.String()
}

func (n *Note) Label() string {
	return n.Title
}

func NewNote(title string, description string) (Note, error) {
	if title == "" {
		return Note{}, fmt.Errorf("title can not be empty")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Note{}, err
	}
	return Note{
		id:          id,
		Title:       title,
		Description: description,
		CreatedAt:   time.Now(),
	}, nil
}

func (n *Note) SetTitle(title string) error {
	if title == "" {
		return fmt.Errorf("title can not be empty")
	}
	n.title = title
	return nil
}
