package storage

import (
	"os"

	"go-backend-toolkit/internal/notes"
)

type JSONRepository struct {
	filename string
}

func NewJSONRepository(filename string) *JSONRepository {
	return &JSONRepository{
		filename: filename,
	}
}

func (r *JSONRepository) Load() (map[int]notes.Note, error) {
	noteStore, err := LoadNotes(r.filename)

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

func (r *JSONRepository) Save(noteStore map[int]notes.Note) error {
	return SaveNotes(r.filename, noteStore)
}
