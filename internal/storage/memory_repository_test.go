package storage

import (
	"testing"

	"go-backend-toolkit/internal/notes"
)

func TestMemoryRepositoryEmpty(t *testing.T) {
	repository := NewMemoryRepository()

	result, err := repository.Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 0 {
		t.Fatalf("expected 0 notes, got %d", len(result))
	}

	if result == nil {
		t.Fatal("expected an empty map, not nil")
	}
}

func TestMemoryRepositorySaveAndLoad(t *testing.T) {
	repository := NewMemoryRepository()

	noteStore := map[int]notes.Note{
		1: {
			ID:      1,
			Title:   "Learning Go",
			Content: "Understanding memory repositories",
		},
	}

	if err := repository.Save(noteStore); err != nil {
		t.Fatalf("failed to save notes: %v", err)
	}

	result, err := repository.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 note, got %d", len(result))
	}

	if result[1] != noteStore[1] {
		t.Fatal("loaded note does not match saved note")
	}
}

func TestMemoryRepositoryLoadIsolation(t *testing.T) {
	repository := NewMemoryRepository()

	noteStore := map[int]notes.Note{
		1: {ID: 1, Title: "First", Content: "First note"},
	}

	if err := repository.Save(noteStore); err != nil {
		t.Fatalf("failed to save notes: %v", err)
	}

	loadedNotes, err := repository.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	delete(loadedNotes, 1)

	result, err := repository.Load()
	if err != nil {
		t.Fatalf("failed to reload notes: %v", err)
	}

	if _, exists := result[1]; !exists {
		t.Fatal("modifying a loaded map should not affect repository data")
	}
}

func TestMemoryRepositorySaveIsolation(t *testing.T) {
	repository := NewMemoryRepository()

	noteStore := map[int]notes.Note{
		1: {ID: 1, Title: "First", Content: "First note"},
	}

	if err := repository.Save(noteStore); err != nil {
		t.Fatalf("failed to save notes: %v", err)
	}

	delete(noteStore, 1)

	result, err := repository.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if _, exists := result[1]; !exists {
		t.Fatal("modifying the original map should not affect saved data")
	}
}

func TestMemoryRepositoryIndependence(t *testing.T) {
	firstRepository := NewMemoryRepository()
	secondRepository := NewMemoryRepository()

	noteStore := map[int]notes.Note{
		1: {ID: 1, Title: "First", Content: "First note"},
	}

	if err := firstRepository.Save(noteStore); err != nil {
		t.Fatalf("failed to save notes: %v", err)
	}

	result, err := secondRepository.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if len(result) != 0 {
		t.Fatal("second repository should remain empty")
	}
}
