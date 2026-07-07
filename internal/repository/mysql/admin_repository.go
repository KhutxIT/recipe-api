package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/godgroup/recipe-api/internal/domain"
)

// AdminRepository implements domain.AdminRepository backed by MySQL.
type AdminRepository struct {
	db *sqlx.DB
}

func NewAdminRepository(db *sqlx.DB) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) GetByUsername(ctx context.Context, username string) (*domain.AdminUser, error) {
	var u domain.AdminUser
	err := r.db.GetContext(ctx, &u,
		`SELECT id, username, password_hash, created_at FROM admin_users WHERE username = ?`, username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get admin: %w", err)
	}
	return &u, nil
}

func (r *AdminRepository) Create(ctx context.Context, u *domain.AdminUser) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO admin_users (username, password_hash) VALUES (?, ?)`,
		u.Username, u.PasswordHash)
	if err != nil {
		return fmt.Errorf("create admin: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("admin id: %w", err)
	}
	u.ID = id
	return nil
}
