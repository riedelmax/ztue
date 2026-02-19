// Package todo contains the application service for the todo bounded context.
// It orchestrates domain objects and repository calls; it has no knowledge of
// transport concerns (gRPC, HTTP) or infrastructure details (SQL).
package todo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	tododom "github.com/riedel/ztue/internal/domain/todo"
)

// Service is the application service for todo operations.
type Service struct {
	lists tododom.ListRepository
	todos tododom.TodoRepository
}

// NewService constructs a Service with the provided repository implementations.
func NewService(lists tododom.ListRepository, todos tododom.TodoRepository) *Service {
	return &Service{lists: lists, todos: todos}
}

// ─── List use-cases ────────────────────────────────────────────────────────────

func (s *Service) CreateList(ctx context.Context, userID, name string) (tododom.List, error) {
	listName, err := tododom.NewListName(name)
	if err != nil {
		return tododom.List{}, fmt.Errorf("invalid list name: %w", err)
	}

	existing, err := s.lists.FindAllByUser(ctx, userID)
	if err != nil {
		return tododom.List{}, fmt.Errorf("fetch lists: %w", err)
	}

	list := tododom.NewList(uuid.NewString(), userID, listName, len(existing))
	if err := s.lists.Save(ctx, list); err != nil {
		return tododom.List{}, fmt.Errorf("save list: %w", err)
	}
	return list, nil
}

func (s *Service) ListLists(ctx context.Context, userID string) ([]tododom.List, error) {
	lists, err := s.lists.FindAllByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch lists: %w", err)
	}
	return lists, nil
}

func (s *Service) DeleteList(ctx context.Context, id, userID string) error {
	if err := s.lists.Delete(ctx, id, userID); err != nil {
		return fmt.Errorf("delete list: %w", err)
	}
	return nil
}

// ─── Todo use-cases ────────────────────────────────────────────────────────────

func (s *Service) CreateTodo(ctx context.Context, userID, listID, title string, dueDate tododom.DueDate) (tododom.Todo, error) {
	todoTitle, err := tododom.NewTodoTitle(title)
	if err != nil {
		return tododom.Todo{}, fmt.Errorf("invalid title: %w", err)
	}

	t := tododom.NewTodo(uuid.NewString(), userID, listID, todoTitle, dueDate)
	if err := s.todos.Save(ctx, t); err != nil {
		return tododom.Todo{}, fmt.Errorf("save todo: %w", err)
	}
	return t, nil
}

func (s *Service) ListTodos(ctx context.Context, userID, listID string) ([]tododom.Todo, error) {
	todos, err := s.todos.FindAllByList(ctx, listID, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch todos: %w", err)
	}
	return todos, nil
}

func (s *Service) CompleteTodo(ctx context.Context, id, userID string) (tododom.Todo, error) {
	t, err := s.todos.FindByID(ctx, id, userID)
	if err != nil {
		return tododom.Todo{}, fmt.Errorf("fetch todo: %w", err)
	}
	t = t.Complete()
	if err := s.todos.Update(ctx, t); err != nil {
		return tododom.Todo{}, fmt.Errorf("update todo: %w", err)
	}
	return t, nil
}

func (s *Service) UncompleteTodo(ctx context.Context, id, userID string) (tododom.Todo, error) {
	t, err := s.todos.FindByID(ctx, id, userID)
	if err != nil {
		return tododom.Todo{}, fmt.Errorf("fetch todo: %w", err)
	}
	t = t.Uncomplete()
	if err := s.todos.Update(ctx, t); err != nil {
		return tododom.Todo{}, fmt.Errorf("update todo: %w", err)
	}
	return t, nil
}

func (s *Service) RescheduleTodo(ctx context.Context, id, userID string, dueDate tododom.DueDate) (tododom.Todo, error) {
	t, err := s.todos.FindByID(ctx, id, userID)
	if err != nil {
		return tododom.Todo{}, fmt.Errorf("fetch todo: %w", err)
	}
	t = t.Reschedule(dueDate)
	if err := s.todos.Update(ctx, t); err != nil {
		return tododom.Todo{}, fmt.Errorf("update todo: %w", err)
	}
	return t, nil
}

func (s *Service) DeleteTodo(ctx context.Context, id, userID string) error {
	if err := s.todos.Delete(ctx, id, userID); err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	return nil
}
