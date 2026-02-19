package todo_test

import (
	"testing"
	"time"

	"github.com/riedel/ztue/internal/domain/todo"
)

// ─── TodoTitle ────────────────────────────────────────────────────────────────

func TestNewTodoTitle(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
		wantVal string
	}{
		{"Buy milk", false, "Buy milk"},
		{"  trimmed  ", false, "trimmed"},
		{"", true, ""},
		{"   ", true, ""},
	}
	for _, tc := range tests {
		title, err := todo.NewTodoTitle(tc.input)
		if (err != nil) != tc.wantErr {
			t.Errorf("NewTodoTitle(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
		}
		if !tc.wantErr && title.String() != tc.wantVal {
			t.Errorf("NewTodoTitle(%q).String() = %q, want %q", tc.input, title.String(), tc.wantVal)
		}
	}
}

// ─── DueDate ──────────────────────────────────────────────────────────────────

func TestDueDate(t *testing.T) {
	t.Run("no due date", func(t *testing.T) {
		d := todo.NoDueDate()
		if d.IsSet() {
			t.Error("NoDueDate().IsSet() should be false")
		}
	})

	t.Run("with due date", func(t *testing.T) {
		now := time.Now()
		d := todo.NewDueDate(now)
		if !d.IsSet() {
			t.Error("NewDueDate().IsSet() should be true")
		}
		if !d.Time().Equal(now.UTC()) {
			t.Errorf("DueDate.Time() = %v, want %v", d.Time(), now.UTC())
		}
	})

	t.Run("stores UTC", func(t *testing.T) {
		loc, _ := time.LoadLocation("America/New_York")
		local := time.Date(2025, 6, 1, 12, 0, 0, 0, loc)
		d := todo.NewDueDate(local)
		if d.Time().Location() != time.UTC {
			t.Error("DueDate should store time in UTC")
		}
	})
}

// ─── Todo aggregate ───────────────────────────────────────────────────────────

func newTestTodo(t *testing.T) todo.Todo {
	t.Helper()
	title, _ := todo.NewTodoTitle("Test todo")
	return todo.NewTodo("id-1", "user-1", "list-1", title, todo.NoDueDate())
}

func TestNewTodo(t *testing.T) {
	td := newTestTodo(t)
	if td.ID != "id-1" {
		t.Errorf("ID = %q, want %q", td.ID, "id-1")
	}
	if td.IsCompleted() {
		t.Error("new todo should not be completed")
	}
	if td.DueDate.IsSet() {
		t.Error("new todo should have no due date")
	}
	if td.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}
}

func TestTodoComplete(t *testing.T) {
	td := newTestTodo(t)

	completed := td.Complete()
	if !completed.IsCompleted() {
		t.Error("todo should be completed after Complete()")
	}
	if completed.CompletedAt == nil {
		t.Error("CompletedAt should be non-nil after Complete()")
	}

	// Idempotent — calling Complete again preserves the original timestamp.
	first := completed.CompletedAt
	again := completed.Complete()
	if again.CompletedAt != first {
		t.Error("Complete() should be idempotent: second call should not change CompletedAt pointer")
	}
}

func TestTodoUncomplete(t *testing.T) {
	td := newTestTodo(t).Complete()
	if !td.IsCompleted() {
		t.Fatal("precondition: todo should be completed")
	}

	uncompleted := td.Uncomplete()
	if uncompleted.IsCompleted() {
		t.Error("todo should not be completed after Uncomplete()")
	}
	if uncompleted.CompletedAt != nil {
		t.Error("CompletedAt should be nil after Uncomplete()")
	}
}

func TestTodoReschedule(t *testing.T) {
	td := newTestTodo(t)
	due := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)

	rescheduled := td.Reschedule(todo.NewDueDate(due))
	if !rescheduled.DueDate.IsSet() {
		t.Error("rescheduled todo should have a due date")
	}
	if !rescheduled.DueDate.Time().Equal(due) {
		t.Errorf("DueDate = %v, want %v", rescheduled.DueDate.Time(), due)
	}

	// Clear the due date.
	cleared := rescheduled.Reschedule(todo.NoDueDate())
	if cleared.DueDate.IsSet() {
		t.Error("cleared todo should have no due date")
	}
}

func TestTodoImmutability(t *testing.T) {
	original := newTestTodo(t)
	_ = original.Complete()
	if original.IsCompleted() {
		t.Error("Complete() must not mutate the original todo")
	}
}
