package postgres

import (
	"context"
	"time"

	"skill_executor/internal/user"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserStorage struct {
	pool *pgxpool.Pool
}

func NewUserStorage(pool *pgxpool.Pool) *UserStorage {
	return &UserStorage{pool: pool}
}

func (s *UserStorage) EnsureUser(ctx context.Context, u user.User) (user.User, error) {
	query := `
INSERT INTO users(id, telegram_id, email, created_at)
VALUES($1, $2, $3, $4)
ON CONFLICT (telegram_id) DO NOTHING;
	`
	var tgid *int64
	if v, ok := u.TgID(); ok {
		tgid = &v
	}
	var e *string
	if v, ok := u.Email(); ok {
		e = &v
	}

	cmdTag, err := s.pool.Exec(ctx, query, u.ID(), tgid, e, u.CreatedAt())
	if err != nil {
		return user.User{}, err
	}
	if cmdTag.RowsAffected() == 1 {
		return u, nil
	}
	query = `
SELECT id, telegram_id, email, created_at
FROM users
WHERE telegram_id = $1
		`
	var (
		id         uuid.UUID
		telegramID *int64
		email      *string
		createdAt  time.Time
	)
	err = s.pool.QueryRow(ctx, query, tgid).Scan(&id, &telegramID, &email, &createdAt)
	if err != nil {
		return user.User{}, err
	}
	return user.Reconstruct(id, telegramID, email, createdAt), nil
}
