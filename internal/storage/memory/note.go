package memory

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"sync"

	"skill_executor/internal/skills/note"

	"github.com/google/uuid"
)

type NoteStorage struct {
	mu       sync.RWMutex
	notes    []note.Note
	notesMap map[uuid.UUID]int
}

func NewNoteStorage() *NoteStorage {
	return &NoteStorage{notesMap: make(map[uuid.UUID]int)}
}

func (s *NoteStorage) Save(ctx context.Context, n note.Note) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i, ok := s.notesMap[n.ID()]; ok {
		s.notes[i] = n
		return nil
	}
	index := len(s.notes)
	s.notes = append(s.notes, n)
	s.notesMap[n.ID()] = index
	return nil
}

func (s *NoteStorage) Query(ctx context.Context, userID uuid.UUID, offset int, limit int) ([]note.Note, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	filtred := make([]note.Note, 0)

	for i := 0; i < len(s.notes); i++ {
		if s.notes[i].UserID() == userID {
			filtred = append(filtred, s.notes[i])
		}
	}
	sort.Slice(filtred, func(i, j int) bool {
		return filtred[i].CreatedAt().After(filtred[j].CreatedAt())
	})

	total := len(filtred)

	start := min(offset, len(filtred))
	end := min(start+limit, len(filtred))

	res := make([]note.Note, end-start)

	copy(res, filtred[start:end])

	return res, total, nil
}

func (s *NoteStorage) GetByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (note.Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	index, ok := s.notesMap[id]

	if !ok {
		return note.Note{}, fmt.Errorf("note %s not found", id)
	}

	if index < 0 || index > len(s.notes)-1 {
		return note.Note{}, fmt.Errorf("data was corrupted")
	}

	n := s.notes[index]
	if n.UserID() != userID {
		// чужая заметка = тот же not-found, чтобы не палить существование id
		return note.Note{}, fmt.Errorf("note %s not found", id)
	}

	return n, nil
}

func (s *NoteStorage) Remove(ctx context.Context, userID uuid.UUID, id uuid.UUID) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	index, ok := s.notesMap[id]

	if !ok {
		return false, fmt.Errorf("note %s note found", id)
	}

	if index < 0 || index > len(s.notes)-1 {
		return false, fmt.Errorf("data was corrupted")
	}

	s.notes = slices.Delete(s.notes, index, index+1)
	delete(s.notesMap, id)

	// slices.Delete сдвинул всё после index на одну позицию влево —
	// переиндексируем мапу: индексы выше удалённого уменьшаем на 1.
	for nid, i := range s.notesMap {
		if i > index {
			s.notesMap[nid] = i - 1
		}
	}

	return true, nil
}

var _ note.NoteStore = (*NoteStorage)(nil)
