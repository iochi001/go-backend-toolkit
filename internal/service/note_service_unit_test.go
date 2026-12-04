package service

import (
	"errors"
	"testing"

	"go-backend-toolkit/internal/notes"
	"go-backend-toolkit/internal/storage"
)

type failingRepository struct {
	loadErr error
	saveErr error
}

type spyRepository struct {
	loadErr   error
	saveErr   error
	loadCalls int
	saveCalls int
}

func (r *failingRepository) Save(noteStore map[int]notes.Note) error {
	return r.saveErr
}

func (r *spyRepository) Load() (map[int]notes.Note, error) {
	r.loadCalls++

	if r.loadErr != nil {
		return nil, r.loadErr
	}

	return make(map[int]notes.Note), nil
}

func (r *spyRepository) Save(noteStore map[int]notes.Note) error {
	r.saveCalls++

	return r.saveErr
}
func TestCreateNoteWithMemoryRepository(t *testing.T) {
	repository := storage.NewMemoryRepository()
	noteService := NewNoteService(repository)

	note, err := noteService.CreateNote(
		"Learning Go",
		"Understanding isolated unit testing",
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

	if note.Content != "Understanding isolated unit testing" {
		t.Fatalf("unexpected content: %s", note.Content)
	}

	savedNotes, err := repository.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if savedNotes[note.ID] != note {
		t.Fatal("saved note does not match created note")
	}
}

func TestCreateInvalidNoteWithMemoryRepository(t *testing.T) {
	repository := storage.NewMemoryRepository()
	noteService := NewNoteService(repository)

	_, err := noteService.CreateNote(
		"",
		"Some content",
	)

	if err == nil {
		t.Fatal("expected an error for an empty title")
	}

	savedNotes, err := repository.Load()
	if err != nil {
		t.Fatalf("failed to load notes: %v", err)
	}

	if len(savedNotes) != 0 {
		t.Fatal("invalid note should not be saved")
	}
}

func (r *failingRepository) Load() (map[int]notes.Note, error) {
	if r.loadErr != nil {
		return nil, r.loadErr
	}

	return make(map[int]notes.Note), nil
}

func TestCreateNoteLoadFailure(t *testing.T) {
	expectedErr := errors.New("failed to load notes")

	repository := &failingRepository{
		loadErr: expectedErr,
	}

	noteService := NewNoteService(repository)

	note, err := noteService.CreateNote(
		"Learning Go",
		"Testing repository failures",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	if note != (notes.Note{}) {
		t.Fatal("expected an empty note after loading failure")
	}
}

func TestCreateNoteSaveFailure(t *testing.T) {
	expectedErr := errors.New("failed to save notes")

	repository := &failingRepository{
		saveErr: expectedErr,
	}

	noteService := NewNoteService(repository)

	note, err := noteService.CreateNote(
		"Learning Go",
		"Testing save failures",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	if note != (notes.Note{}) {
		t.Fatal("expected an empty note after saving failure")
	}
}

func TestCreateNoteSkipsSaveOnLoadFailure(t *testing.T) {
	repository := &spyRepository{
		loadErr: errors.New("loading failed"),
	}

	noteService := NewNoteService(repository)

	_, err := noteService.CreateNote(
		"Learning Go",
		"Understanding test spies",
	)

	if err == nil {
		t.Fatal("expected a loading error")
	}

	if repository.loadCalls != 1 {
		t.Fatalf(
			"expected 1 load call, got %d",
			repository.loadCalls,
		)
	}

	if repository.saveCalls != 0 {
		t.Fatalf(
			"expected 0 save calls, got %d",
			repository.saveCalls,
		)
	}
}

func TestCreateNoteSkipsSaveOnValidationFailure(t *testing.T) {
	repository := &spyRepository{}
	noteService := NewNoteService(repository)

	_, err := noteService.CreateNote(
		"",
		"Some content",
	)

	if err == nil {
		t.Fatal("expected a validation error")
	}

	if repository.loadCalls != 1 {
		t.Fatalf(
			"expected 1 load call, got %d",
			repository.loadCalls,
		)
	}

	if repository.saveCalls != 0 {
		t.Fatalf(
			"expected 0 save calls, got %d",
			repository.saveCalls,
		)
	}
}

func TestCreateNoteRepositoryInteractions(t *testing.T) {
	repository := &spyRepository{}
	noteService := NewNoteService(repository)

	_, err := noteService.CreateNote(
		"Learning Go",
		"Testing repository interactions",
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repository.loadCalls != 1 {
		t.Fatalf(
			"expected 1 load call, got %d",
			repository.loadCalls,
		)
	}

	if repository.saveCalls != 1 {
		t.Fatalf(
			"expected 1 save call, got %d",
			repository.saveCalls,
		)
	}
}

func TestServiceLoadFailures(t *testing.T) {
	expectedErr := errors.New("repository loading failed")

	tests := []struct {
		name      string
		operation func(*NoteService) error
	}{
		{
			name: "list notes",
			operation: func(s *NoteService) error {
				_, err := s.ListNotes()
				return err
			},
		},
		{
			name: "find note",
			operation: func(s *NoteService) error {
				_, err := s.FindNote(1)
				return err
			},
		},
		{
			name: "update note",
			operation: func(s *NoteService) error {
				return s.UpdateNote(
					1,
					"Updated title",
					"Updated content",
				)
			},
		},
		{
			name: "delete note",
			operation: func(s *NoteService) error {
				return s.DeleteNote(1)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &spyRepository{
				loadErr: expectedErr,
			}

			noteService := NewNoteService(repository)

			err := tt.operation(noteService)

			if !errors.Is(err, expectedErr) {
				t.Fatalf(
					"expected error %v, got %v",
					expectedErr,
					err,
				)
			}

			if repository.saveCalls != 0 {
				t.Fatal("save should not be called after load failure")
			}
		})
	}
}
