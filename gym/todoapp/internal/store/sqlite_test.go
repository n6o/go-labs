package store

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestSQLiteStorage_Content(t *testing.T) {
	// Use in-memory SQLite for testing
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	s, err := NewSQLiteStorage(db)
	if err != nil {
		t.Fatalf("failed to create storage: %v", err)
	}

	ctx := context.Background()

	// Test Create
	todo := &Todo{
		Title:     "Test SQLite",
		Completed: false,
		CreatedAt: time.Now(),
	}
	if err := s.Create(ctx, todo); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if todo.ID == 0 {
		t.Fatal("ID not assigned")
	}

	// Test Get
	got, err := s.Get(ctx, todo.ID)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Title != todo.Title {
		t.Errorf("expected title %q, got %q", todo.Title, got.Title)
	}

	// Test Update
	got.Completed = true
	if err := s.Update(ctx, got); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	updated, err := s.Get(ctx, todo.ID)
	if err != nil {
		t.Fatalf("Get after update failed: %v", err)
	}
	if !updated.Completed {
		t.Error("expected completed to be true")
	}

	// Test Delete
	if err := s.Delete(ctx, todo.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err = s.Get(ctx, todo.ID)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %hv", err)
	}
}
