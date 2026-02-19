package todo_test

import (
	"testing"

	"github.com/riedel/ztue/internal/domain/todo"
)

// ─── ListName ─────────────────────────────────────────────────────────────────

func TestNewListName(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
		wantVal string
	}{
		{"Work", false, "Work"},
		{"  Personal  ", false, "Personal"},
		{"", true, ""},
		{"   ", true, ""},
	}
	for _, tc := range tests {
		name, err := todo.NewListName(tc.input)
		if (err != nil) != tc.wantErr {
			t.Errorf("NewListName(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
		}
		if !tc.wantErr && name.String() != tc.wantVal {
			t.Errorf("NewListName(%q).String() = %q, want %q", tc.input, name.String(), tc.wantVal)
		}
	}
}

// ─── List aggregate ───────────────────────────────────────────────────────────

func newTestList(t *testing.T) todo.List {
	t.Helper()
	name, _ := todo.NewListName("Work")
	return todo.NewList("list-1", "user-1", name, 0)
}

func TestNewList(t *testing.T) {
	l := newTestList(t)
	if l.ID != "list-1" {
		t.Errorf("ID = %q, want %q", l.ID, "list-1")
	}
	if l.Name.String() != "Work" {
		t.Errorf("Name = %q, want %q", l.Name.String(), "Work")
	}
	if l.Position != 0 {
		t.Errorf("Position = %d, want 0", l.Position)
	}
	if l.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}
}

func TestListRename(t *testing.T) {
	l := newTestList(t)
	newName, _ := todo.NewListName("Personal")

	renamed := l.Rename(newName)
	if renamed.Name.String() != "Personal" {
		t.Errorf("Rename: Name = %q, want %q", renamed.Name.String(), "Personal")
	}

	// Original unchanged.
	if l.Name.String() != "Work" {
		t.Error("Rename() must not mutate the original list")
	}
}
