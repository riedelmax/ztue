package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/riedel/ztue/internal/domain/identity"
)

type SQLiteUserRepository struct {
	db *sql.DB
}

func NewSQLiteUserRepository(db *sql.DB) *SQLiteUserRepository {
	return &SQLiteUserRepository{db: db}
}

func (r *SQLiteUserRepository) Save(ctx context.Context, user identity.User) error {
	const q = `INSERT INTO users (id, created_at) VALUES (?, ?)`
	_, err := r.db.ExecContext(ctx, q, user.ID, user.CreatedAt.Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *SQLiteUserRepository) FindByID(ctx context.Context, id string) (identity.User, error) {
	const q = `SELECT id, created_at FROM users WHERE id = ?`
	row := r.db.QueryRowContext(ctx, q, id)

	var userID, createdAtStr string
	if err := row.Scan(&userID, &createdAtStr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return identity.User{}, fmt.Errorf("user not found")
		}
		return identity.User{}, fmt.Errorf("scan user: %w", err)
	}

	createdAt, _ := parseTime(createdAtStr)
	return identity.User{ID: userID, CreatedAt: createdAt.UTC()}, nil
}

func (r *SQLiteUserRepository) Exists(ctx context.Context, id string) (bool, error) {
	const q = `SELECT 1 FROM users WHERE id = ? LIMIT 1`
	row := r.db.QueryRowContext(ctx, q, id)
	var dummy int
	err := row.Scan(&dummy)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("exists check: %w", err)
	}
	return true, nil
}
