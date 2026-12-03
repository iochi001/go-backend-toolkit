package service

import (
	"path/filepath"
	"testing"

	"go-backend-toolkit/internal/notes"
	"go-backend-toolkit/internal/storage"
)

func TestCreateNote(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")

	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	note, err := noteService.CreateNote(
		"Learning Go",
		"Understanding service layers",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if note.ID != 1 {
		t.Fatalf("expected ID 1, got %d", note.ID)
	}

	if note.Title != "Learning Go" {
		t.Fatalf("unexpected title: %s", note.Title)
	}

	if note.Content != "Understanding service layers" {
		t.Fatalf("unexpected content: %s", note.Content)
	}

	savedNotes, err := storage.LoadNotes(filename)
	if err != nil {
		t.Fatalf("failed to load saved notes: %v", err)
	}

	savedNote, exists := savedNotes[note.ID]

	if !exists {
		t.Fatal("expected note to exist in storage")
	}

	if savedNote != note {
		t.Fatal("saved note does not match created note")
	}
}

func TestSequentialNoteIDs(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	firstNote, err := noteService.CreateNote(
		"First note",
		"First content",
	)
	if err != nil {
		t.Fatalf("failed to create first note: %v", err)
	}

	secondNote, err := noteService.CreateNote(
		"Second note",
		"Second content",
	)
	if err != nil {
		t.Fatalf("failed to create second note: %v", err)
	}

	if firstNote.ID != 1 {
		t.Fatalf("expected first ID to be 1, got %d", firstNote.ID)
	}

	if secondNote.ID != 2 {
		t.Fatalf("expected second ID to be 2, got %d", secondNote.ID)
	}

	savedNotes, err := storage.LoadNotes(filename)
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if len(savedNotes) != 2 {
		t.Fatalf("expected 2 saved notes, got %d", len(savedNotes))
	}
}

func TestCreateInvalidNote(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	_, err := noteService.CreateNote(
		"",
		"Some content",
	)

	if err == nil {
		t.Fatal("expected an error for an empty title")
	}

	savedNotes, err := noteService.loadNotes()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if len(savedNotes) != 0 {
		t.Fatal("invalid note should not be persisted")
	}
}

func TestListNotes(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	noteStore := map[int]notes.Note{
		3: {ID: 3, Title: "Third", Content: "Third note"},
		1: {ID: 1, Title: "First", Content: "First note"},
		2: {ID: 2, Title: "Second", Content: "Second note"},
	}

	if err := storage.SaveNotes(filename, noteStore); err != nil {
		t.Fatalf("failed to save notes: %v", err)
	}

	result, err := noteService.ListNotes()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 3 {
		t.Fatalf("expected 3 notes, got %d", len(result))
	}

	for i, note := range result {
		expectedID := i + 1

		if note.ID != expectedID {
			t.Fatalf("expected ID %d, got %d", expectedID, note.ID)
		}
	}
}

func TestListEmptyNotes(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	result, err := noteService.ListNotes()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 0 {
		t.Fatalf("expected 0 notes, got %d", len(result))
	}

	if result == nil {
		t.Fatal("expected an empty slice, not nil")
	}
}

func TestFindNote(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	createdNote, err := noteService.CreateNote(
		"Learning Go",
		"Understanding error propagation",
	)
	if err != nil {
		t.Fatalf("failed to create note: %v", err)
	}

	foundNote, err := noteService.FindNote(createdNote.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if foundNote != createdNote {
		t.Fatalf("expected %v, got %v", createdNote, foundNote)
	}
}

func TestFindNonexistentNote(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	note, err := noteService.FindNote(999)

	if err == nil {
		t.Fatal("expected an error for a nonexistent note")
	}

	if note != (notes.Note{}) {
		t.Fatal("expected an empty note")
	}
}

func TestUpdateNote(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	originalNote, err := noteService.CreateNote(
		"Original title",
		"Original content",
	)
	if err != nil {
		t.Fatalf("failed to create note: %v", err)
	}

	err = noteService.UpdateNote(
		originalNote.ID,
		"Updated title",
		"Updated content",
	)
	if err != nil {
		t.Fatalf("failed to update note: %v", err)
	}

	updatedNote, err := noteService.FindNote(originalNote.ID)
	if err != nil {
		t.Fatalf("failed to retrieve updated note: %v", err)
	}

	if updatedNote.ID != originalNote.ID {
		t.Fatal("note ID should not change")
	}

	if updatedNote.Title != "Updated title" {
		t.Fatalf("unexpected title: %s", updatedNote.Title)
	}

	if updatedNote.Content != "Updated content" {
		t.Fatalf("unexpected content: %s", updatedNote.Content)
	}
}

func TestUpdateNonexistentNote(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	err := noteService.UpdateNote(
		999,
		"Updated title",
		"Updated content",
	)

	if err == nil {
		t.Fatal("expected an error when updating a nonexistent note")
	}
}

func TestUpdateInvalidNote(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	originalNote, err := noteService.CreateNote(
		"Original title",
		"Original content",
	)
	if err != nil {
		t.Fatalf("failed to create note: %v", err)
	}

	err = noteService.UpdateNote(
		originalNote.ID,
		"",
		"Updated content",
	)

	if err == nil {
		t.Fatal("expected an error for an empty title")
	}

	savedNote, err := noteService.FindNote(originalNote.ID)
	if err != nil {
		t.Fatalf("failed to retrieve note: %v", err)
	}

	if savedNote != originalNote {
		t.Fatal("failed update should not modify the original note")
	}
}

func TestDeleteNote(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	firstNote, err := noteService.CreateNote(
		"First note",
		"First content",
	)
	if err != nil {
		t.Fatalf("failed to create first note: %v", err)
	}

	secondNote, err := noteService.CreateNote(
		"Second note",
		"Second content",
	)
	if err != nil {
		t.Fatalf("failed to create second note: %v", err)
	}

	err = noteService.DeleteNote(firstNote.ID)
	if err != nil {
		t.Fatalf("failed to delete note: %v", err)
	}

	result, err := noteService.ListNotes()
	if err != nil {
		t.Fatalf("failed to list notes: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 remaining note, got %d", len(result))
	}

	if result[0] != secondNote {
		t.Fatal("remaining note does not match expected note")
	}
}

func TestDeleteNonexistentNote(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "notes.json")
	repository := storage.NewJSONRepository(filename)
	noteService := NewNoteService(repository)

	err := noteService.DeleteNote(999)

	if err == nil {
		t.Fatal("expected an error when deleting a nonexistent note")
	}
}
