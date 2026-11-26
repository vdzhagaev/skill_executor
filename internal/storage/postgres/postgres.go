package postgres

import (
	"context"
	"embed"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*
var migrations embed.FS

func DoMigrations(databaseURL string) error {
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		// logging here or upper
		return err
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, databaseURL)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}

type PgStorage struct {
	pool *pgxpool.Pool
}

func Connect(ctx context.Context, databaseURL string) (*PgStorage, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	return &PgStorage{pool: pool}, nil
}

func (s *PgStorage) Close() {
	s.pool.Close()
}

func (s *PgStorage) Pool() *pgxpool.Pool {
	return s.pool
}
