package todo

import (
	"testing"
	"time"
)

func TestMemoryStore_CRUD(t *testing.T) {
	fixed := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	s := NewMemoryStore(func() time.Time { return fixed })

	created, err := s.Create("  buy milk  ")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != 1 {
		t.Fatalf("expected ID=1, got %d", created.ID)
	}
	if created.Title != "buy milk" {
		t.Fatalf("expected trimmed title, got %q", created.Title)
	}
	if created.Done {
		t.Fatalf("expected Done=false")
	}
	if !created.CreatedAt.Equal(fixed) || !created.UpdatedAt.Equal(fixed) {
		t.Fatalf("expected fixed timestamps, got created=%v updated=%v", created.CreatedAt, created.UpdatedAt)
	}

	got, err := s.Get(created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != created.Title {
		t.Fatalf("expected %q, got %q", created.Title, got.Title)
	}

	items, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	newTitle := "buy oat milk"
	done := true
	updated, err := s.Update(created.ID, Patch{Title: &newTitle, Done: &done})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Title != newTitle || updated.Done != true {
		t.Fatalf("unexpected updated values: %+v", updated)
	}
	if !updated.UpdatedAt.After(updated.CreatedAt) && !updated.UpdatedAt.Equal(updated.CreatedAt) {
		t.Fatalf("expected UpdatedAt >= CreatedAt")
	}

	if err := s.Delete(created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(created.ID); err == nil {
		t.Fatalf("expected Get after Delete to error")
	}
}

func TestMemoryStore_Validation(t *testing.T) {
	s := NewMemoryStore(time.Now)

	if _, err := s.Create("   "); err == nil {
		t.Fatalf("expected Create to fail for empty title")
	}

	title := "   "
	_, err := s.Update(123, Patch{Title: &title})
	if err == nil {
		t.Fatalf("expected Update to fail for missing ID")
	}
}
