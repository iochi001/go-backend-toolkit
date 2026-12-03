package service

import "go-backend-toolkit/internal/notes"

type NoteRepository interface {
	Load() (map[int]notes.Note, error)
	Save(noteStore map[int]notes.Note) error
}
