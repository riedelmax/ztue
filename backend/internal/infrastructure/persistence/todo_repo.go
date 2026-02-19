package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	tododom "github.com/riedel/ztue/internal/domain/todo"
)

type SQLiteTodoRepository struct {
	db *sql.DB
}

func NewSQLiteTodoRepository(db *sql.DB) *SQLiteTodoRepository {
	return &SQLiteTodoRepository{db: db}
}

func (r *SQLiteTodoRepository) Save(ctx context.Context, t tododom.Todo) error {
	const q = `INSERT INTO todos (id, user_id, list_id, title, due_date, completed_at, created_at)
	           VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, q,
		t.ID, t.UserID, t.ListID, t.Title.String(),
		nullableTime(t.DueDate.Time(), t.DueDate.IsSet()),
		nullableTimePtr(t.CompletedAt),
		t.CreatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("insert todo: %w", err)
	}
	return nil
}

func (r *SQLiteTodoRepository) FindByID(ctx context.Context, id, userID string) (tododom.Todo, error) {
	const q = `SELECT id, user_id, list_id, title, due_date, completed_at, created_at
	           FROM todos WHERE id = ? AND user_id = ?`
	row := r.db.QueryRowContext(ctx, q, id, userID)
	return scanTodo(row)
}

func (r *SQLiteTodoRepository) FindAllByList(ctx context.Context, listID, userID string) ([]tododom.Todo, error) {
	const q = `SELECT id, user_id, list_id, title, due_date, completed_at, created_at
	           FROM todos WHERE list_id = ? AND user_id = ? ORDER BY created_at ASC`
	rows, err := r.db.QueryContext(ctx, q, listID, userID)
	if err != nil {
		return nil, fmt.Errorf("query todos: %w", err)
	}
	defer rows.Close()

	var todos []tododom.Todo
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, rows.Err()
}

func (r *SQLiteTodoRepository) Update(ctx context.Context, t tododom.Todo) error {
	const q = `UPDATE todos SET title = ?, due_date = ?, completed_at = ? WHERE id = ? AND user_id = ?`
	res, err := r.db.ExecContext(ctx, q,
		t.Title.String(),
		nullableTime(t.DueDate.Time(), t.DueDate.IsSet()),
		nullableTimePtr(t.CompletedAt),
		t.ID, t.UserID,
	)
	if err != nil {
		return fmt.Errorf("update todo: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("todo not found")
	}
	return nil
}

func (r *SQLiteTodoRepository) Delete(ctx context.Context, id, userID string) error {
	const q = `DELETE FROM todos WHERE id = ? AND user_id = ?`
	res, err := r.db.ExecContext(ctx, q, id, userID)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("todo not found")
	}
	return nil
}

func scanTodo(s scanner) (tododom.Todo, error) {
	var (
		id, userID, listID, title string
		dueDateStr                sql.NullString
		completedAtStr            sql.NullString
		createdAtStr              string
	)
	if err := s.Scan(&id, &userID, &listID, &title, &dueDateStr, &completedAtStr, &createdAtStr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return tododom.Todo{}, fmt.Errorf("todo not found")
		}
		return tododom.Todo{}, fmt.Errorf("scan todo: %w", err)
	}

	todoTitle, err := tododom.NewTodoTitle(title)
	if err != nil {
		return tododom.Todo{}, err
	}

	var dueDate tododom.DueDate
	if dueDateStr.Valid {
		t, err := parseTime(dueDateStr.String)
		if err == nil {
			dueDate = tododom.NewDueDate(t)
		}
	}

	var completedAt *time.Time
	if completedAtStr.Valid {
		t, err := parseTime(completedAtStr.String)
		if err == nil {
			completedAt = &t
		}
	}

	createdAt, _ := parseTime(createdAtStr)

	return tododom.Todo{
		ID:          id,
		UserID:      userID,
		ListID:      listID,
		Title:       todoTitle,
		DueDate:     dueDate,
		CompletedAt: completedAt,
		CreatedAt:   createdAt.UTC(),
	}, nil
}

func nullableTime(t time.Time, valid bool) any {
	if !valid {
		return nil
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func nullableTimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999Z", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse time %q", s)
}
