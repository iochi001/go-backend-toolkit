package cli

import (
	"bytes"
	"strings"
	"testing"

	"go-backend-toolkit/internal/service"
	"go-backend-toolkit/internal/storage"
)

func setupTestCLI() (*CLI, *service.NoteService, *bytes.Buffer) {
	repository := storage.NewMemoryRepository()
	noteService := service.NewNoteService(repository)

	buffer := &bytes.Buffer{}

	app := NewCLI(noteService, buffer)

	return app, noteService, buffer
}

func TestHelpCommand(t *testing.T) {
	app, _, buffer := setupTestCLI()

	app.Run([]string{"help"})

	output := buffer.String()

	if !strings.Contains(output, "Available commands:") {
		t.Fatalf("expected help message, got %q", output)
	}
}

func TestCreateCommand(t *testing.T) {
	app, noteService, buffer := setupTestCLI()

	app.Run([]string{
		"create",
		"Learning Go",
		"Understanding CLI testing",
	})

	output := buffer.String()

	if !strings.Contains(output, "Note created successfully. ID: 1") {
		t.Fatalf("unexpected output: %q", output)
	}

	note, err := noteService.FindNote(1)
	if err != nil {
		t.Fatalf("failed to retrieve created note: %v", err)
	}

	if note.Title != "Learning Go" {
		t.Fatalf("unexpected title: %s", note.Title)
	}

	if note.Content != "Understanding CLI testing" {
		t.Fatalf("unexpected content: %s", note.Content)
	}
}

func TestUnknownCommand(t *testing.T) {
	app, _, buffer := setupTestCLI()

	app.Run([]string{"unknown"})

	output := buffer.String()

	if !strings.Contains(output, "Unknown command: unknown") {
		t.Fatalf("expected unknown command message, got %q", output)
	}

	if !strings.Contains(output, "Available commands:") {
		t.Fatal("expected help message after unknown command")
	}
}

func TestListCommand(t *testing.T) {
	app, _, buffer := setupTestCLI()

	app.Run([]string{
		"create",
		"First note",
		"First content",
	})

	app.Run([]string{
		"create",
		"Second note",
		"Second content",
	})

	buffer.Reset()

	app.Run([]string{"list"})

	output := buffer.String()

	if !strings.Contains(output, "First note") {
		t.Fatal("expected first note in output")
	}

	if !strings.Contains(output, "Second note") {
		t.Fatal("expected second note in output")
	}

	if !strings.Contains(output, "Total notes: 2") {
		t.Fatalf("unexpected output: %q", output)
	}
}

func TestListEmptyCommand(t *testing.T) {
	app, _, buffer := setupTestCLI()

	app.Run([]string{"list"})

	output := buffer.String()

	if !strings.Contains(output, "No notes found.") {
		t.Fatalf("unexpected output: %q", output)
	}
}

func TestViewCommand(t *testing.T) {
	app, noteService, buffer := setupTestCLI()

	note, err := noteService.CreateNote(
		"Learning Go",
		"Understanding CLI testing",
	)
	if err != nil {
		t.Fatalf("failed to create note: %v", err)
	}

	app.Run([]string{"view", "1"})

	output := buffer.String()

	if !strings.Contains(output, "Note Details") {
		t.Fatal("expected note details heading")
	}

	if !strings.Contains(output, note.Title) {
		t.Fatal("expected note title in output")
	}

	if !strings.Contains(output, note.Content) {
		t.Fatal("expected note content in output")
	}
}

func TestViewNonexistentNoteCommand(t *testing.T) {
	app, _, buffer := setupTestCLI()

	app.Run([]string{"view", "999"})

	output := buffer.String()

	if !strings.Contains(output, "note with ID 999 not found") {
		t.Fatalf("unexpected output: %q", output)
	}
}

func TestUpdateCommand(t *testing.T) {
	app, noteService, buffer := setupTestCLI()

	originalNote, err := noteService.CreateNote(
		"Original title",
		"Original content",
	)
	if err != nil {
		t.Fatalf("failed to create note: %v", err)
	}

	app.Run([]string{
		"update",
		"1",
		"Updated title",
		"Updated content",
	})

	output := buffer.String()

	if !strings.Contains(output, "Note updated successfully. ID: 1") {
		t.Fatalf("unexpected output: %q", output)
	}

	updatedNote, err := noteService.FindNote(originalNote.ID)
	if err != nil {
		t.Fatalf("failed to retrieve updated note: %v", err)
	}

	if updatedNote.Title != "Updated title" {
		t.Fatalf("unexpected title: %s", updatedNote.Title)
	}

	if updatedNote.Content != "Updated content" {
		t.Fatalf("unexpected content: %s", updatedNote.Content)
	}
}

func TestDeleteCommand(t *testing.T) {
	app, noteService, buffer := setupTestCLI()

	note, err := noteService.CreateNote(
		"Temporary note",
		"Testing deletion",
	)
	if err != nil {
		t.Fatalf("failed to create note: %v", err)
	}

	app.Run([]string{"delete", "1"})

	output := buffer.String()

	if !strings.Contains(output, "Note deleted successfully. ID: 1") {
		t.Fatalf("unexpected output: %q", output)
	}

	result, err := noteService.ListNotes()
	if err != nil {
		t.Fatalf("failed to list notes: %v", err)
	}

	if len(result) != 0 {
		t.Fatal("expected repository to be empty after deletion")
	}

	_, err = noteService.FindNote(note.ID)
	if err == nil {
		t.Fatal("deleted note should no longer exist")
	}
}

func TestDeleteNonexistentNoteCommand(t *testing.T) {
	app, _, buffer := setupTestCLI()

	app.Run([]string{"delete", "999"})

	output := buffer.String()

	if !strings.Contains(output, "note with ID 999 not found") {
		t.Fatalf("unexpected output: %q", output)
	}
}

func TestInvalidCommandArguments(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "missing create arguments",
			args:     []string{"create"},
			expected: "Usage:",
		},
		{
			name:     "missing view ID",
			args:     []string{"view"},
			expected: "Usage:",
		},
		{
			name:     "invalid view ID",
			args:     []string{"view", "abc"},
			expected: "Invalid note ID",
		},
		{
			name:     "missing update arguments",
			args:     []string{"update"},
			expected: "Usage:",
		},
		{
			name:     "invalid update ID",
			args:     []string{"update", "abc", "Title", "Content"},
			expected: "Invalid note ID",
		},
		{
			name:     "missing delete ID",
			args:     []string{"delete"},
			expected: "Usage:",
		},
		{
			name:     "invalid delete ID",
			args:     []string{"delete", "abc"},
			expected: "Invalid note ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, _, buffer := setupTestCLI()

			app.Run(tt.args)

			output := buffer.String()

			if !strings.Contains(output, tt.expected) {
				t.Fatalf(
					"expected %q in output, got %q",
					tt.expected,
					output,
				)
			}
		})
	}
}
