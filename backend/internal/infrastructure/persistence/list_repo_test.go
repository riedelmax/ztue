package persistence_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/riedel/ztue/internal/db"
	tododom "github.com/riedel/ztue/internal/domain/todo"
	"github.com/riedel/ztue/internal/infrastructure/persistence"

	_ "modernc.org/sqlite"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })

	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Seed a user so foreign key constraints are satisfied.
	if _, err := sqlDB.Exec(`INSERT INTO users (id) VALUES ('user-1'), ('user-2')`); err != nil {
		t.Fatalf("seed users: %v", err)
	}
	return sqlDB
}

func newTestList(t *testing.T, id, userID, name string, position int) tododom.List {
	t.Helper()
	n, err := tododom.NewListName(name)
	if err != nil {
		t.Fatalf("NewListName: %v", err)
	}
	return tododom.NewList(id, userID, n, position)
}

func TestListRepo_SaveAndFindByID(t *testing.T) {
	repo := persistence.NewSQLiteListRepository(newTestDB(t))
	ctx := context.Background()

	l := newTestList(t, "list-1", "user-1", "Work", 0)
	if err := repo.Save(ctx, l); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := repo.FindByID(ctx, "list-1", "user-1")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.ID != l.ID {
		t.Errorf("ID = %q, want %q", got.ID, l.ID)
	}
	if got.Name.String() != "Work" {
		t.Errorf("Name = %q, want Work", got.Name.String())
	}
	if got.Position != 0 {
		t.Errorf("Position = %d, want 0", got.Position)
	}
}

func TestListRepo_FindByID_NotFound(t *testing.T) {
	repo := persistence.NewSQLiteListRepository(newTestDB(t))
	_, err := repo.FindByID(context.Background(), "nonexistent", "user-1")
	if err == nil {
		t.Error("expected error for nonexistent list")
	}
}

func TestListRepo_FindByID_WrongUser(t *testing.T) {
	repo := persistence.NewSQLiteListRepository(newTestDB(t))
	ctx := context.Background()

	l := newTestList(t, "list-1", "user-1", "Work", 0)
	repo.Save(ctx, l)

	_, err := repo.FindByID(ctx, "list-1", "user-2")
	if err == nil {
		t.Error("expected error when fetching list with wrong userID")
	}
}

func TestListRepo_FindAllByUser(t *testing.T) {
	repo := persistence.NewSQLiteListRepository(newTestDB(t))
	ctx := context.Background()

	repo.Save(ctx, newTestList(t, "l1", "user-1", "Work", 0))
	repo.Save(ctx, newTestList(t, "l2", "user-1", "Personal", 1))
	repo.Save(ctx, newTestList(t, "l3", "user-2", "Other", 0))

	lists, err := repo.FindAllByUser(ctx, "user-1")
	if err != nil {
		t.Fatalf("FindAllByUser: %v", err)
	}
	if len(lists) != 2 {
		t.Errorf("got %d lists, want 2", len(lists))
	}
}

func TestListRepo_FindAllByUser_OrderByPosition(t *testing.T) {
	repo := persistence.NewSQLiteListRepository(newTestDB(t))
	ctx := context.Background()

	repo.Save(ctx, newTestList(t, "l2", "user-1", "B", 1))
	repo.Save(ctx, newTestList(t, "l1", "user-1", "A", 0))

	lists, _ := repo.FindAllByUser(ctx, "user-1")
	if len(lists) != 2 {
		t.Fatalf("got %d lists, want 2", len(lists))
	}
	if lists[0].Name.String() != "A" {
		t.Errorf("first list = %q, want A (ordered by position)", lists[0].Name.String())
	}
}

func TestListRepo_Delete(t *testing.T) {
	repo := persistence.NewSQLiteListRepository(newTestDB(t))
	ctx := context.Background()

	l := newTestList(t, "list-1", "user-1", "Work", 0)
	repo.Save(ctx, l)

	if err := repo.Delete(ctx, "list-1", "user-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err := repo.FindByID(ctx, "list-1", "user-1")
	if err == nil {
		t.Error("expected error after delete")
	}
}

func TestListRepo_Delete_NotFound(t *testing.T) {
	repo := persistence.NewSQLiteListRepository(newTestDB(t))
	err := repo.Delete(context.Background(), "nonexistent", "user-1")
	if err == nil {
		t.Error("expected error when deleting nonexistent list")
	}
}
