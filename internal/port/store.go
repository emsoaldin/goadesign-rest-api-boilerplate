package port

import (
	"context"

	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/domain"
	"github.com/google/uuid"
)

// UserRepository defines persistence operations for users.
// Implementations can back onto PostgreSQL, MySQL, Supabase, etc.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
}

// Store is the aggregate database adapter contract.
// Swap implementations (postgres, mysql, supabase) without changing business logic.
type Store interface {
	Users() UserRepository
	Ping(ctx context.Context) error
	Close() error
	Migrate(ctx context.Context) error
}
