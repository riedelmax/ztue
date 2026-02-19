package todo

import (
	"errors"
	"strings"
	"time"
)

// ListName is a value object: a non-empty, trimmed list name.
type ListName struct {
	value string
}

func NewListName(s string) (ListName, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return ListName{}, errors.New("list name must not be empty")
	}
	return ListName{value: s}, nil
}

func (n ListName) String() string { return n.value }

// List is the aggregate root for the todo bounded context's list concept.
type List struct {
	ID        string
	UserID    string
	Name      ListName
	Position  int
	CreatedAt time.Time
}

// NewList creates a List aggregate. ID must be a pre-generated UUID.
func NewList(id, userID string, name ListName, position int) List {
	return List{
		ID:        id,
		UserID:    userID,
		Name:      name,
		Position:  position,
		CreatedAt: time.Now().UTC(),
	}
}

// Rename returns a copy of the list with a new name.
func (l List) Rename(name ListName) List {
	l.Name = name
	return l
}
