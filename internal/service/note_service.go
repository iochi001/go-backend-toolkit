package service

import (
	"os"

	"go-backend-toolkit/internal/notes"
	"go-backend-toolkit/internal/storage"
)

type NoteService struct {
	filename string
}

func NewNoteService(filename string) *NoteService {
	return &NoteService{
		filename: filename,
	}
}

func (s *NoteService) loadNotes() (map[int]notes.Note, error) {
	noteStore, err := storage.LoadNotes(s.filename)

	if err != nil {
		if os.IsNotExist(err) {
			return make(map[int]notes.Note), nil
		}
		return nil, err
	}

	if noteStore == nil {
		noteStore = make(map[int]notes.Note)
	}

	return noteStore, nil
}

func (s *NoteService) saveNotes(noteStore map[int]notes.Note) error {
	return storage.SaveNotes(s.filename, noteStore)
}

func (s *NoteService) nextNoteID(noteStore map[int]notes.Note) int {
	newID := 1

	for id := range noteStore {
		if id >= newID {
			newID = id + 1
		}
	}

	return newID
}

func (s *NoteService) CreateNote(title string, content string) (notes.Note, error) {
	noteStore, err := s.loadNotes()
	if err != nil {
		return notes.Note{}, err
	}

	newID := s.nextNoteID(noteStore)

	note := notes.Note{
		ID:      newID,
		Title:   title,
		Content: content,
	}

	if err := notes.CreateNote(noteStore, note); err != nil {
		return notes.Note{}, err
	}

	if err := s.saveNotes(noteStore); err != nil {
		return notes.Note{}, err
	}

	return note, nil
}
