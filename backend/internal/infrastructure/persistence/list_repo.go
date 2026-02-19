package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	tododom "github.com/riedel/ztue/internal/domain/todo"
)

type SQLiteListRepository struct {
	db *sql.DB
}

func NewSQLiteListRepository(db *sql.DB) *SQLiteListRepository {
	return &SQLiteListRepository{db: db}
}

func (r *SQLiteListRepository) Save(ctx context.Context, list tododom.List) error {
	const q = `INSERT INTO lists (id, user_id, name, position, created_at) VALUES (?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, q,
		list.ID, list.UserID, list.Name.String(), list.Position,
		list.CreatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("insert list: %w", err)
	}
	return nil
}

func (r *SQLiteListRepository) FindByID(ctx context.Context, id, userID string) (tododom.List, error) {
	const q = `SELECT id, user_id, name, position, created_at FROM lists WHERE id = ? AND user_id = ?`
	row := r.db.QueryRowContext(ctx, q, id, userID)
	return scanList(row)
}

func (r *SQLiteListRepository) FindAllByUser(ctx context.Context, userID string) ([]tododom.List, error) {
	const q = `SELECT id, user_id, name, position, created_at FROM lists WHERE user_id = ? ORDER BY position ASC, created_at ASC`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("query lists: %w", err)
	}
	defer rows.Close()

	var lists []tododom.List
	for rows.Next() {
		l, err := scanList(rows)
		if err != nil {
			return nil, err
		}
		lists = append(lists, l)
	}
	return lists, rows.Err()
}

func (r *SQLiteListRepository) Delete(ctx context.Context, id, userID string) error {
	const q = `DELETE FROM lists WHERE id = ? AND user_id = ?`
	res, err := r.db.ExecContext(ctx, q, id, userID)
	if err != nil {
		return fmt.Errorf("delete list: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("list not found")
	}
	return nil
}

// scanner is satisfied by both *sql.Row and *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

func scanList(s scanner) (tododom.List, error) {
	var (
		id, userID, name string
		position         int
		createdAtStr     string
	)
	if err := s.Scan(&id, &userID, &name, &position, &createdAtStr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return tododom.List{}, fmt.Errorf("list not found")
		}
		return tododom.List{}, fmt.Errorf("scan list: %w", err)
	}

	listName, err := tododom.NewListName(name)
	if err != nil {
		return tododom.List{}, err
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtStr)
	if err != nil {
		createdAt, _ = time.Parse("2006-01-02T15:04:05.999Z", createdAtStr)
	}

	return tododom.List{
		ID:        id,
		UserID:    userID,
		Name:      listName,
		Position:  position,
		CreatedAt: createdAt.UTC(),
	}, nil
}
