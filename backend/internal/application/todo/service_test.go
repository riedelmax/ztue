package todo_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	apptodo "github.com/riedel/ztue/internal/application/todo"
	tododom "github.com/riedel/ztue/internal/domain/todo"
)

// ─── In-memory fakes ─────────────────────────────────────────────────────────

type fakeListRepo struct {
	lists map[string]tododom.List
}

func newFakeListRepo() *fakeListRepo {
	return &fakeListRepo{lists: make(map[string]tododom.List)}
}

func (r *fakeListRepo) Save(_ context.Context, l tododom.List) error {
	r.lists[l.ID] = l
	return nil
}

func (r *fakeListRepo) FindByID(_ context.Context, id, userID string) (tododom.List, error) {
	l, ok := r.lists[id]
	if !ok || l.UserID != userID {
		return tododom.List{}, fmt.Errorf("list not found")
	}
	return l, nil
}

func (r *fakeListRepo) FindAllByUser(_ context.Context, userID string) ([]tododom.List, error) {
	var out []tododom.List
	for _, l := range r.lists {
		if l.UserID == userID {
			out = append(out, l)
		}
	}
	return out, nil
}

func (r *fakeListRepo) Delete(_ context.Context, id, userID string) error {
	l, ok := r.lists[id]
	if !ok || l.UserID != userID {
		return fmt.Errorf("list not found")
	}
	delete(r.lists, id)
	return nil
}

type fakeTodoRepo struct {
	todos map[string]tododom.Todo
}

func newFakeTodoRepo() *fakeTodoRepo {
	return &fakeTodoRepo{todos: make(map[string]tododom.Todo)}
}

func (r *fakeTodoRepo) Save(_ context.Context, t tododom.Todo) error {
	r.todos[t.ID] = t
	return nil
}

func (r *fakeTodoRepo) FindByID(_ context.Context, id, userID string) (tododom.Todo, error) {
	t, ok := r.todos[id]
	if !ok || t.UserID != userID {
		return tododom.Todo{}, fmt.Errorf("todo not found")
	}
	return t, nil
}

func (r *fakeTodoRepo) FindAllByList(_ context.Context, listID, userID string) ([]tododom.Todo, error) {
	var out []tododom.Todo
	for _, t := range r.todos {
		if t.ListID == listID && t.UserID == userID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *fakeTodoRepo) Update(_ context.Context, t tododom.Todo) error {
	if _, ok := r.todos[t.ID]; !ok {
		return fmt.Errorf("todo not found")
	}
	r.todos[t.ID] = t
	return nil
}

func (r *fakeTodoRepo) Delete(_ context.Context, id, userID string) error {
	t, ok := r.todos[id]
	if !ok || t.UserID != userID {
		return fmt.Errorf("todo not found")
	}
	delete(r.todos, id)
	return nil
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func newTestService() (*apptodo.Service, *fakeListRepo, *fakeTodoRepo) {
	lr := newFakeListRepo()
	tr := newFakeTodoRepo()
	return apptodo.NewService(lr, tr), lr, tr
}

const (
	testUserID = "user-1"
	testListID = "list-1"
)

// ─── List use-cases ───────────────────────────────────────────────────────────

func TestCreateList(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	l, err := svc.CreateList(ctx, testUserID, "Work")
	if err != nil {
		t.Fatalf("CreateList: %v", err)
	}
	if l.ID == "" {
		t.Error("expected non-empty ID")
	}
	if l.UserID != testUserID {
		t.Errorf("UserID = %q, want %q", l.UserID, testUserID)
	}
	if l.Name.String() != "Work" {
		t.Errorf("Name = %q, want Work", l.Name.String())
	}
}

func TestCreateList_EmptyName(t *testing.T) {
	svc, _, _ := newTestService()
	_, err := svc.CreateList(context.Background(), testUserID, "")
	if err == nil {
		t.Error("expected error for empty list name")
	}
}

func TestCreateList_Position(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	first, _ := svc.CreateList(ctx, testUserID, "First")
	second, _ := svc.CreateList(ctx, testUserID, "Second")

	if first.Position != 0 {
		t.Errorf("first list position = %d, want 0", first.Position)
	}
	if second.Position != 1 {
		t.Errorf("second list position = %d, want 1", second.Position)
	}
}

func TestListLists(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	svc.CreateList(ctx, testUserID, "A")
	svc.CreateList(ctx, testUserID, "B")
	svc.CreateList(ctx, "other-user", "C")

	lists, err := svc.ListLists(ctx, testUserID)
	if err != nil {
		t.Fatalf("ListLists: %v", err)
	}
	if len(lists) != 2 {
		t.Errorf("got %d lists, want 2", len(lists))
	}
}

func TestDeleteList(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	l, _ := svc.CreateList(ctx, testUserID, "To delete")
	if err := svc.DeleteList(ctx, l.ID, testUserID); err != nil {
		t.Fatalf("DeleteList: %v", err)
	}

	lists, _ := svc.ListLists(ctx, testUserID)
	if len(lists) != 0 {
		t.Error("expected no lists after delete")
	}
}

func TestDeleteList_WrongUser(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	l, _ := svc.CreateList(ctx, testUserID, "My list")
	err := svc.DeleteList(ctx, l.ID, "other-user")
	if err == nil {
		t.Error("expected error when deleting another user's list")
	}
}

// ─── Todo use-cases ───────────────────────────────────────────────────────────

func seedList(t *testing.T, svc *apptodo.Service) tododom.List {
	t.Helper()
	l, err := svc.CreateList(context.Background(), testUserID, "Work")
	if err != nil {
		t.Fatalf("seed list: %v", err)
	}
	return l
}

func TestCreateTodo(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()
	l := seedList(t, svc)

	td, err := svc.CreateTodo(ctx, testUserID, l.ID, "Buy milk", tododom.NoDueDate())
	if err != nil {
		t.Fatalf("CreateTodo: %v", err)
	}
	if td.ID == "" {
		t.Error("expected non-empty ID")
	}
	if td.Title.String() != "Buy milk" {
		t.Errorf("Title = %q, want Buy milk", td.Title.String())
	}
	if td.IsCompleted() {
		t.Error("new todo should not be completed")
	}
}

func TestCreateTodo_EmptyTitle(t *testing.T) {
	svc, _, _ := newTestService()
	l := seedList(t, svc)
	_, err := svc.CreateTodo(context.Background(), testUserID, l.ID, "", tododom.NoDueDate())
	if err == nil {
		t.Error("expected error for empty todo title")
	}
}

func TestListTodos(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()
	l := seedList(t, svc)

	svc.CreateTodo(ctx, testUserID, l.ID, "Task 1", tododom.NoDueDate())
	svc.CreateTodo(ctx, testUserID, l.ID, "Task 2", tododom.NoDueDate())

	todos, err := svc.ListTodos(ctx, testUserID, l.ID)
	if err != nil {
		t.Fatalf("ListTodos: %v", err)
	}
	if len(todos) != 2 {
		t.Errorf("got %d todos, want 2", len(todos))
	}
}

func TestCompleteTodo(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()
	l := seedList(t, svc)

	td, _ := svc.CreateTodo(ctx, testUserID, l.ID, "Task", tododom.NoDueDate())
	completed, err := svc.CompleteTodo(ctx, td.ID, testUserID)
	if err != nil {
		t.Fatalf("CompleteTodo: %v", err)
	}
	if !completed.IsCompleted() {
		t.Error("todo should be completed")
	}
}

func TestUncompleteTodo(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()
	l := seedList(t, svc)

	td, _ := svc.CreateTodo(ctx, testUserID, l.ID, "Task", tododom.NoDueDate())
	svc.CompleteTodo(ctx, td.ID, testUserID)

	uncompleted, err := svc.UncompleteTodo(ctx, td.ID, testUserID)
	if err != nil {
		t.Fatalf("UncompleteTodo: %v", err)
	}
	if uncompleted.IsCompleted() {
		t.Error("todo should not be completed after Uncomplete")
	}
}

func TestRescheduleTodo(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()
	l := seedList(t, svc)

	td, _ := svc.CreateTodo(ctx, testUserID, l.ID, "Task", tododom.NoDueDate())
	due := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)

	rescheduled, err := svc.RescheduleTodo(ctx, td.ID, testUserID, tododom.NewDueDate(due))
	if err != nil {
		t.Fatalf("RescheduleTodo: %v", err)
	}
	if !rescheduled.DueDate.IsSet() {
		t.Error("rescheduled todo should have a due date")
	}
	if !rescheduled.DueDate.Time().Equal(due) {
		t.Errorf("DueDate = %v, want %v", rescheduled.DueDate.Time(), due)
	}
}

func TestDeleteTodo(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()
	l := seedList(t, svc)

	td, _ := svc.CreateTodo(ctx, testUserID, l.ID, "Task", tododom.NoDueDate())
	if err := svc.DeleteTodo(ctx, td.ID, testUserID); err != nil {
		t.Fatalf("DeleteTodo: %v", err)
	}

	todos, _ := svc.ListTodos(ctx, testUserID, l.ID)
	if len(todos) != 0 {
		t.Error("expected no todos after delete")
	}
}
