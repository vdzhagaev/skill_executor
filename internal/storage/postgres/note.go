package postgres

import (
	"context"
	"time"

	"skill_executor/internal/skills/note"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NoteStorage struct {
	pool *pgxpool.Pool
}

func NewNoteStorage(pool *pgxpool.Pool) *NoteStorage {
	return &NoteStorage{pool: pool}
}

func (s *NoteStorage) Save(ctx context.Context, n note.Note) error {
	query := `
	INSERT INTO notes(id, user_id, title, description, created_at)
	VALUES($1, $2, $3, $4, $5)
	ON CONFLICT(id)
	DO UPDATE SET title = $3, description = $4
	`
	cmdTag, err := s.pool.Exec(ctx, query,
		n.ID(), n.UserID(), n.Label(), n.Description, n.CreatedAt(),
	)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 1 {
		// TODO: logging note created
	} else {
		// TODO: logging note updated
	}
	return nil
}

func (s *NoteStorage) Query(
	ctx context.Context,
	userID uuid.UUID,
	offset int, limit int,
) ([]note.Note, int, error) {
	query := `
	SELECT
		id, title, description, created_at,
	 	COUNT(*) OVER () AS total_count
	FROM notes
	WHERE user_id = $1
	ORDER BY created_at DESC
	LIMIT $2 OFFSET $3
	`

	rows, err := s.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	notes := make([]note.Note, 0)
	var totalCount int

	for rows.Next() {
		var (
			id          uuid.UUID
			title       string
			description string
			createdAt   time.Time
		)

		if err = rows.Scan(&id, &title, &description, &createdAt, &totalCount); err != nil {
			return nil, 0, err
		}

		notes = append(notes, *note.ReconstructNote(id, userID, title, description, createdAt))
	}

	if rows.Err() != nil {
		return nil, 0, rows.Err()
	}

	return notes, totalCount, nil
}

func (s *NoteStorage) GetByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (note.Note, error) {
	query := `
	SELECT title, description, created_at
	FROM notes
	WHERE id = $1 AND user_id = $2
	`
	row := s.pool.QueryRow(ctx, query, id, userID)
	var (
		title       string
		description string
		createdAt   time.Time
	)

	if err := row.Scan(&title, &description, &createdAt); err != nil {
		return note.Note{}, err
	}

	return *note.ReconstructNote(id, userID, title, description, createdAt), nil
}

func (s *NoteStorage) Remove(ctx context.Context, userID uuid.UUID, id uuid.UUID) (bool, error) {
	query := `
	DELETE FROM notes
	WHERE id = $1 AND user_id = $2
	`

	cmdTag, err := s.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return false, err
	}

	if cmdTag.RowsAffected() == 0 {
		return false, nil
	}
	return true, nil
}

var _ note.NoteStore = (*NoteStorage)(nil)
