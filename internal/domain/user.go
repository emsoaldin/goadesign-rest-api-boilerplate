package domain

import (
	"time"

	"github.com/google/uuid"
)

// User is the domain entity for an application user.
type User struct {
	ID           uuid.UUID
	FirstName    string
	LastName     string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
