package service

import (
	"os"
	"sort"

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

func (s *NoteService) ListNotes() ([]notes.Note, error) {
	noteStore, err := s.loadNotes()
	if err != nil {
		return nil, err
	}

	result := make([]notes.Note, 0, len(noteStore))

	for _, note := range noteStore {
		result = append(result, note)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result, nil
}

func (s *NoteService) FindNote(id int) (notes.Note, error) {
	noteStore, err := s.loadNotes()
	if err != nil {
		return notes.Note{}, err
	}

	return notes.FindNote(noteStore, id)
}

func (s *NoteService) UpdateNote(id int, title string, content string) error {
	noteStore, err := s.loadNotes()
	if err != nil {
		return err
	}

	updatedNote := notes.Note{
		Title:   title,
		Content: content,
	}

	if err := notes.UpdateNote(noteStore, id, updatedNote); err != nil {
		return err
	}

	return s.saveNotes(noteStore)
}

func (s *NoteService) DeleteNote(id int) error {
	noteStore, err := s.loadNotes()
	if err != nil {
		return err
	}

	if err := notes.DeleteNote(noteStore, id); err != nil {
		return err
	}

	return s.saveNotes(noteStore)
}
