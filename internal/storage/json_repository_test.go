package storage

import (
	"go-backend-toolkit/internal/notes"
	"os"
	"path/filepath"
	"testing"
)

func TestJSONRepositoryMissingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")

	repository := NewJSONRepository(filename)

	result, err := repository.Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected an initialized map")
	}

	if len(result) != 0 {
		t.Fatalf("expected 0 notes, got %d", len(result))
	}
}

func TestJSONRepositorySaveAndLoad(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")

	repository := NewJSONRepository(filename)

	noteStore := map[int]notes.Note{
		1: {
			ID:      1,
			Title:   "Learning Go",
			Content: "Testing JSON repositories",
		},
		2: {
			ID:      2,
			Title:   "Backend Development",
			Content: "Understanding persistence",
		},
	}

	if err := repository.Save(noteStore); err != nil {
		t.Fatalf("failed to save notes: %v", err)
	}

	result, err := repository.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if len(result) != len(noteStore) {
		t.Fatalf(
			"expected %d notes, got %d",
			len(noteStore),
			len(result),
		)
	}

	for id, expectedNote := range noteStore {
		if result[id] != expectedNote {
			t.Fatalf("note with ID %d does not match", id)
		}
	}
}

func TestJSONRepositoryPersistence(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")

	firstRepository := NewJSONRepository(filename)

	noteStore := map[int]notes.Note{
		1: {
			ID:      1,
			Title:   "Persistent note",
			Content: "Data survives repository replacement",
		},
	}

	if err := firstRepository.Save(noteStore); err != nil {
		t.Fatalf("failed to save notes: %v", err)
	}

	secondRepository := NewJSONRepository(filename)

	result, err := secondRepository.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if result[1] != noteStore[1] {
		t.Fatal("expected saved note to remain available")
	}
}

func TestJSONRepositoryCorruptedFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")

	invalidJSON := []byte(`{"invalid":`)

	if err := os.WriteFile(filename, invalidJSON, 0644); err != nil {
		t.Fatalf("failed to create corrupted file: %v", err)
	}

	repository := NewJSONRepository(filename)

	result, err := repository.Load()

	if err == nil {
		t.Fatal("expected an error for corrupted JSON")
	}

	if result != nil {
		t.Fatal("expected nil result after decoding failure")
	}
}

func TestJSONRepositoryNullFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")

	if err := os.WriteFile(filename, []byte("null"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	repository := NewJSONRepository(filename)

	result, err := repository.Load()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected an initialized map")
	}

	if len(result) != 0 {
		t.Fatalf("expected 0 notes, got %d", len(result))
	}
}

func TestJSONRepositorySaveFailure(t *testing.T) {
	filename := filepath.Join(
		t.TempDir(),
		"nonexistent-directory",
		"notes.json",
	)

	repository := NewJSONRepository(filename)

	noteStore := map[int]notes.Note{
		1: {
			ID:      1,
			Title:   "Test note",
			Content: "Testing write failures",
		},
	}

	err := repository.Save(noteStore)

	if err == nil {
		t.Fatal("expected an error when saving fails")
	}
}
