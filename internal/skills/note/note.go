package note

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Note struct {
	id          uuid.UUID
	userID      uuid.UUID
	title       string
	Description string
	createdAt   time.Time
}

func (n *Note) ID() uuid.UUID {
	return n.id
}

func (n *Note) Label() string {
	return n.title
}

func (n *Note) UserID() uuid.UUID {
	return n.userID
}

func NewNote(userID uuid.UUID, title string, description string) (*Note, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	n := Note{
		id:          id,
		userID:      userID,
		Description: description,
		createdAt:   time.Now(),
	}
	if err := n.SetTitle(title); err != nil {
		return nil, err
	}
	return &n, nil
}

func (n *Note) SetTitle(title string) error {
	if title == "" {
		return fmt.Errorf("title can not be empty")
	}
	n.title = title
	return nil
}

func (n *Note) CreatedAt() time.Time {
	return n.createdAt
}

func ReconstructNote(id uuid.UUID, userID uuid.UUID, title string, description string, createdAt time.Time) *Note {
	return &Note{
		id:          id,
		userID:      userID,
		title:       title,
		Description: description,
		createdAt:   createdAt,
	}
}
