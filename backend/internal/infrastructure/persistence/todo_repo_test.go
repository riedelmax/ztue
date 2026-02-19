package persistence_test

import (
	"context"
	"testing"
	"time"

	tododom "github.com/riedel/ztue/internal/domain/todo"
	"github.com/riedel/ztue/internal/infrastructure/persistence"
)

// seedList inserts a list into the DB so todos can reference it via FK.
func seedList(t *testing.T, db interface {
	Save(context.Context, tododom.List) error
}, listID, userID string) {
	t.Helper()
	name, _ := tododom.NewListName("Work")
	l := tododom.NewList(listID, userID, name, 0)
	if err := db.Save(context.Background(), l); err != nil {
		t.Fatalf("seedList: %v", err)
	}
}

func newTestTodo(t *testing.T, id, userID, listID, title string, dueDate tododom.DueDate) tododom.Todo {
	t.Helper()
	tt, err := tododom.NewTodoTitle(title)
	if err != nil {
		t.Fatalf("NewTodoTitle: %v", err)
	}
	return tododom.NewTodo(id, userID, listID, tt, dueDate)
}

func TestTodoRepo_SaveAndFindByID(t *testing.T) {
	sqlDB := newTestDB(t)
	listRepo := persistence.NewSQLiteListRepository(sqlDB)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	ctx := context.Background()

	seedList(t, listRepo, "list-1", "user-1")

	td := newTestTodo(t, "todo-1", "user-1", "list-1", "Buy milk", tododom.NoDueDate())
	if err := todoRepo.Save(ctx, td); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := todoRepo.FindByID(ctx, "todo-1", "user-1")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.ID != "todo-1" {
		t.Errorf("ID = %q, want todo-1", got.ID)
	}
	if got.Title.String() != "Buy milk" {
		t.Errorf("Title = %q, want Buy milk", got.Title.String())
	}
	if got.IsCompleted() {
		t.Error("newly saved todo should not be completed")
	}
	if got.DueDate.IsSet() {
		t.Error("newly saved todo should have no due date")
	}
}

func TestTodoRepo_SaveWithDueDate(t *testing.T) {
	sqlDB := newTestDB(t)
	listRepo := persistence.NewSQLiteListRepository(sqlDB)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	ctx := context.Background()

	seedList(t, listRepo, "list-1", "user-1")

	due := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	td := newTestTodo(t, "todo-1", "user-1", "list-1", "Deadline task", tododom.NewDueDate(due))
	todoRepo.Save(ctx, td)

	got, _ := todoRepo.FindByID(ctx, "todo-1", "user-1")
	if !got.DueDate.IsSet() {
		t.Error("expected due date to be set")
	}
	if !got.DueDate.Time().Equal(due) {
		t.Errorf("DueDate = %v, want %v", got.DueDate.Time(), due)
	}
}

func TestTodoRepo_FindByID_WrongUser(t *testing.T) {
	sqlDB := newTestDB(t)
	listRepo := persistence.NewSQLiteListRepository(sqlDB)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	ctx := context.Background()

	seedList(t, listRepo, "list-1", "user-1")
	todoRepo.Save(ctx, newTestTodo(t, "todo-1", "user-1", "list-1", "Task", tododom.NoDueDate()))

	_, err := todoRepo.FindByID(ctx, "todo-1", "user-2")
	if err == nil {
		t.Error("expected error when fetching todo with wrong userID")
	}
}

func TestTodoRepo_FindAllByList(t *testing.T) {
	sqlDB := newTestDB(t)
	listRepo := persistence.NewSQLiteListRepository(sqlDB)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	ctx := context.Background()

	seedList(t, listRepo, "list-1", "user-1")
	seedList(t, listRepo, "list-2", "user-1")

	todoRepo.Save(ctx, newTestTodo(t, "t1", "user-1", "list-1", "Task 1", tododom.NoDueDate()))
	todoRepo.Save(ctx, newTestTodo(t, "t2", "user-1", "list-1", "Task 2", tododom.NoDueDate()))
	todoRepo.Save(ctx, newTestTodo(t, "t3", "user-1", "list-2", "Other", tododom.NoDueDate()))

	todos, err := todoRepo.FindAllByList(ctx, "list-1", "user-1")
	if err != nil {
		t.Fatalf("FindAllByList: %v", err)
	}
	if len(todos) != 2 {
		t.Errorf("got %d todos, want 2", len(todos))
	}
}

func TestTodoRepo_Update_Complete(t *testing.T) {
	sqlDB := newTestDB(t)
	listRepo := persistence.NewSQLiteListRepository(sqlDB)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	ctx := context.Background()

	seedList(t, listRepo, "list-1", "user-1")
	td := newTestTodo(t, "todo-1", "user-1", "list-1", "Task", tododom.NoDueDate())
	todoRepo.Save(ctx, td)

	completed := td.Complete()
	if err := todoRepo.Update(ctx, completed); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, _ := todoRepo.FindByID(ctx, "todo-1", "user-1")
	if !got.IsCompleted() {
		t.Error("todo should be completed after update")
	}
	if got.CompletedAt == nil {
		t.Error("CompletedAt should be non-nil after update")
	}
}

func TestTodoRepo_Update_Reschedule(t *testing.T) {
	sqlDB := newTestDB(t)
	listRepo := persistence.NewSQLiteListRepository(sqlDB)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	ctx := context.Background()

	seedList(t, listRepo, "list-1", "user-1")
	td := newTestTodo(t, "todo-1", "user-1", "list-1", "Task", tododom.NoDueDate())
	todoRepo.Save(ctx, td)

	due := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	rescheduled := td.Reschedule(tododom.NewDueDate(due))
	todoRepo.Update(ctx, rescheduled)

	got, _ := todoRepo.FindByID(ctx, "todo-1", "user-1")
	if !got.DueDate.IsSet() {
		t.Error("expected due date after reschedule update")
	}
	if !got.DueDate.Time().Equal(due) {
		t.Errorf("DueDate = %v, want %v", got.DueDate.Time(), due)
	}
}

func TestTodoRepo_Delete(t *testing.T) {
	sqlDB := newTestDB(t)
	listRepo := persistence.NewSQLiteListRepository(sqlDB)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	ctx := context.Background()

	seedList(t, listRepo, "list-1", "user-1")
	td := newTestTodo(t, "todo-1", "user-1", "list-1", "Task", tododom.NoDueDate())
	todoRepo.Save(ctx, td)

	if err := todoRepo.Delete(ctx, "todo-1", "user-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err := todoRepo.FindByID(ctx, "todo-1", "user-1")
	if err == nil {
		t.Error("expected error after delete")
	}
}

func TestTodoRepo_Delete_NotFound(t *testing.T) {
	sqlDB := newTestDB(t)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	err := todoRepo.Delete(context.Background(), "nonexistent", "user-1")
	if err == nil {
		t.Error("expected error when deleting nonexistent todo")
	}
}

func TestTodoRepo_CascadeDeleteWithList(t *testing.T) {
	sqlDB := newTestDB(t)
	listRepo := persistence.NewSQLiteListRepository(sqlDB)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	ctx := context.Background()

	seedList(t, listRepo, "list-1", "user-1")
	todoRepo.Save(ctx, newTestTodo(t, "t1", "user-1", "list-1", "Task", tododom.NoDueDate()))
	todoRepo.Save(ctx, newTestTodo(t, "t2", "user-1", "list-1", "Task 2", tododom.NoDueDate()))

	// Deleting the list should cascade to todos.
	if err := listRepo.Delete(ctx, "list-1", "user-1"); err != nil {
		t.Fatalf("Delete list: %v", err)
	}

	todos, err := todoRepo.FindAllByList(ctx, "list-1", "user-1")
	if err != nil {
		t.Fatalf("FindAllByList after cascade: %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("expected 0 todos after cascade delete, got %d", len(todos))
	}
}
