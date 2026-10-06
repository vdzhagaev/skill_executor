package storage

import (
	"fmt"
	"sync"

	"skill_executor/internal/noteskill"
)

type MemoryStorage struct {
	mu       sync.RWMutex
	notes    []noteskill.Note
	notesMap map[string]int
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{notesMap: make(map[string]int)}
}

func (ms *MemoryStorage) Save(note noteskill.Note) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	if i, ok := ms.notesMap[note.ID()]; ok {
		ms.notes[i] = note
		return nil
	}
	index := len(ms.notes)
	ms.notes = append(ms.notes, note)
	ms.notesMap[note.ID()] = index
	return nil
}

func (ms *MemoryStorage) Query(offset uint, limit uint) []noteskill.Note {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	start := min(int(offset), len(ms.notes))
	end := min(start+int(limit), len(ms.notes))

	res := make([]noteskill.Note, end-start)

	copy(res, ms.notes[start:end])

	return res
}

func (ms *MemoryStorage) GetByID(id string) (noteskill.Note, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	index, ok := ms.notesMap[id]

	if !ok {
		return noteskill.Note{}, fmt.Errorf("note %s not found", id)
	}

	if index < 0 || index > len(ms.notes)-1 {
		return noteskill.Note{}, fmt.Errorf("data was corrupted")
	}

	return ms.notes[index], nil
}
