package domain

import (
	"context"
	"time"
)

// AdminUser is an administrator account that can manage recipes.
type AdminUser struct {
	ID           int64     `db:"id"`
	Username     string    `db:"username"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}

// AdminRepository is the persistence port for admin accounts.
type AdminRepository interface {
	// GetByUsername returns the admin with the given username, or
	// ErrNotFound if it does not exist.
	GetByUsername(ctx context.Context, username string) (*AdminUser, error)
	// Create persists a new admin account.
	Create(ctx context.Context, u *AdminUser) error
}
