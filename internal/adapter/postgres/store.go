package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/config"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/port"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Store is a PostgreSQL implementation of port.Store.
type Store struct {
	db    *sql.DB
	users *UserRepository
}

// NewStore opens a PostgreSQL connection pool and returns a Store.
func NewStore(cfg config.DBConfig) (*Store, error) {
	db, err := sql.Open("pgx", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxConns)
	db.SetMaxIdleConns(cfg.MaxConns / 2)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	s := &Store{db: db}
	s.users = NewUserRepository(db)
	return s, nil
}

// Users returns the user repository.
func (s *Store) Users() port.UserRepository {
	return s.users
}

// Ping checks database connectivity.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Close closes the underlying connection pool.
func (s *Store) Close() error {
	return s.db.Close()
}

// Migrate applies schema migrations.
func (s *Store) Migrate(ctx context.Context) error {
	const q = `
CREATE TABLE IF NOT EXISTS users (
    id          UUID PRIMARY KEY,
    first_name  TEXT NOT NULL,
    last_name   TEXT NOT NULL,
    email       TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
`
	if _, err := s.db.ExecContext(ctx, q); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

// Ensure Store implements port.Store.
var _ port.Store = (*Store)(nil)
