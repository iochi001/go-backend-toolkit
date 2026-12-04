package storage

import "go-backend-toolkit/internal/notes"

type MemoryRepository struct {
	noteStore map[int]notes.Note
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		noteStore: make(map[int]notes.Note),
	}
}

func (r *MemoryRepository) Load() (map[int]notes.Note, error) {
	result := make(map[int]notes.Note, len(r.noteStore))

	for id, note := range r.noteStore {
		result[id] = note
	}

	return result, nil
}

func (r *MemoryRepository) Save(noteStore map[int]notes.Note) error {
	result := make(map[int]notes.Note, len(noteStore))

	for id, note := range noteStore {
		result[id] = note
	}

	r.noteStore = result

	return nil
}
