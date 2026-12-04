package notes

import "testing"

func TestCreateNote(t *testing.T) {
	noteStore := make(map[int]Note)

	note := Note{
		ID:      1,
		Title:   "Learning Go",
		Content: "Learning automated testing",
	}

	err := CreateNote(noteStore, note)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(noteStore) != 1 {
		t.Fatalf("expected 1 note, got %d", len(noteStore))
	}
}

func TestCreateDuplicateNote(t *testing.T) {
	noteStore := make(map[int]Note)

	note := Note{
		ID:      1,
		Title:   "Learning Go",
		Content: "Testing duplicate IDs",
	}

	// First creation should succeed.
	err := CreateNote(noteStore, note)

	if err != nil {
		t.Fatalf("unexpected error on first creation: %v", err)
	}

	// Second creation should fail.
	err = CreateNote(noteStore, note)

	if err == nil {
		t.Fatal("expected an error for duplicate note ID")
	}
}

func TestUpdateNote(t *testing.T) {
	noteStore := map[int]Note{
		1: {
			ID:      1,
			Title:   "Old title",
			Content: "Old content",
		},
	}

	updatedNote := Note{
		Title:   "New title",
		Content: "New content",
	}

	err := UpdateNote(noteStore, 1, updatedNote)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	note := noteStore[1]

	if note.Title != "New title" {
		t.Errorf("expected title 'New title', got %q", note.Title)
	}

	if note.Content != "New content" {
		t.Errorf("expected content 'New content', got %q", note.Content)
	}

	if note.ID != 1 {
		t.Errorf("expected ID 1, got %d", note.ID)
	}
}

func TestUpdateNonexistentNote(t *testing.T) {
	noteStore := make(map[int]Note)

	updatedNote := Note{
		Title:   "New title",
		Content: "New content",
	}

	err := UpdateNote(noteStore, 99, updatedNote)

	if err == nil {
		t.Fatal("expected an error when updating a nonexistent note")
	}
}

func TestUpdateNoteWithInvalidContent(t *testing.T) {
	noteStore := map[int]Note{
		1: {
			ID:      1,
			Title:   "Original title",
			Content: "Original content",
		},
	}

	updatedNote := Note{
		Title:   "",
		Content: "New content",
	}

	err := UpdateNote(noteStore, 1, updatedNote)

	if err == nil {
		t.Fatal("expected an error for an empty title")
	}

	if noteStore[1].Title != "Original title" {
		t.Error("original note should remain unchanged after failed update")
	}
}

func TestDeleteNote(t *testing.T) {
	noteStore := map[int]Note{
		1: {ID: 1, Title: "First", Content: "First note"},
		2: {ID: 2, Title: "Second", Content: "Second note"},
	}

	err := DeleteNote(noteStore, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if _, exists := noteStore[1]; exists {
		t.Fatal("expected note with ID 1 to be deleted")
	}

	if _, exists := noteStore[2]; !exists {
		t.Fatal("expected note with ID 2 to remain")
	}
}

func TestDeleteNonexistentNote(t *testing.T) {
	noteStore := make(map[int]Note)

	err := DeleteNote(noteStore, 99)
	if err == nil {
		t.Fatal("expected an error when deleting a nonexistent note")
	}
}

func TestFindNote(t *testing.T) {
	expectedNote := Note{
		ID:      1,
		Title:   "Learning Go",
		Content: "Testing note retrieval",
	}

	noteStore := map[int]Note{
		1: expectedNote,
	}

	result, err := FindNote(noteStore, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result != expectedNote {
		t.Fatalf("expected %v, got %v", expectedNote, result)
	}
}

func TestFindNonexistentNote(t *testing.T) {
	noteStore := make(map[int]Note)

	result, err := FindNote(noteStore, 999)

	if err == nil {
		t.Fatal("expected a note not found error")
	}

	if result != (Note{}) {
		t.Fatal("expected an empty note")
	}
}

func TestValidateNote(t *testing.T) {
	tests := []struct {
		name      string
		note      Note
		wantError bool
	}{
		{
			name: "valid note",
			note: Note{
				Title:   "Learning Go",
				Content: "Valid content",
			},
			wantError: false,
		},
		{
			name: "empty title",
			note: Note{
				Title:   "",
				Content: "Some content",
			},
			wantError: true,
		},
		{
			name: "empty content",
			note: Note{
				Title:   "Some title",
				Content: "",
			},
			wantError: true,
		},
		{
			name: "whitespace title",
			note: Note{
				Title:   "   ",
				Content: "Some content",
			},
			wantError: true,
		},
		{
			name: "whitespace content",
			note: Note{
				Title:   "Some title",
				Content: "   ",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNote(tt.note)

			if (err != nil) != tt.wantError {
				t.Fatalf(
					"expected error: %t, got %v",
					tt.wantError,
					err,
				)
			}
		})
	}
}
