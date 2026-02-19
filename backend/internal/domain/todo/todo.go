package todo

import (
	"errors"
	"strings"
	"time"
)

// TodoTitle is a value object: a non-empty, trimmed title.
type TodoTitle struct {
	value string
}

func NewTodoTitle(s string) (TodoTitle, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return TodoTitle{}, errors.New("todo title must not be empty")
	}
	return TodoTitle{value: s}, nil
}

func (t TodoTitle) String() string { return t.value }

// DueDate is a value object wrapping an optional deadline.
type DueDate struct {
	t     time.Time
	valid bool
}

func NewDueDate(t time.Time) DueDate  { return DueDate{t: t.UTC(), valid: true} }
func NoDueDate() DueDate              { return DueDate{} }
func (d DueDate) IsSet() bool         { return d.valid }
func (d DueDate) Time() time.Time     { return d.t }

// Todo is the aggregate root for a single task.
// It references its List by ID only — never by object pointer.
type Todo struct {
	ID          string
	UserID      string
	ListID      string
	Title       TodoTitle
	DueDate     DueDate
	CompletedAt *time.Time
	CreatedAt   time.Time
}

// NewTodo creates a Todo aggregate. ID must be a pre-generated UUID.
func NewTodo(id, userID, listID string, title TodoTitle, dueDate DueDate) Todo {
	return Todo{
		ID:        id,
		UserID:    userID,
		ListID:    listID,
		Title:     title,
		DueDate:   dueDate,
		CreatedAt: time.Now().UTC(),
	}
}

// Complete marks the todo as done. Idempotent.
func (t Todo) Complete() Todo {
	if t.CompletedAt != nil {
		return t
	}
	now := time.Now().UTC()
	t.CompletedAt = &now
	return t
}

// Uncomplete clears the completion timestamp.
func (t Todo) Uncomplete() Todo {
	t.CompletedAt = nil
	return t
}

// Reschedule returns a copy with a new due date.
func (t Todo) Reschedule(d DueDate) Todo {
	t.DueDate = d
	return t
}

// IsCompleted reports whether the todo has been completed.
func (t Todo) IsCompleted() bool { return t.CompletedAt != nil }
