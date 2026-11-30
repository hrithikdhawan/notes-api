package repository

import (
	"errors"
	"myCode/model"
	"sync"
	"time"
)

type noteStore struct {
	mu     sync.RWMutex
	notes  map[int]model.Note
	nextID int
}

type NotesRepository interface {
	Create(model.Note)
	GetAllNotes() []model.Note
	GetNotesById(int) (model.Note, error)
	UpdateNoteById(int, model.Note) error
	DeleteNoteById(int) error
}

func NewNoteRepository() NotesRepository {
	return &noteStore{
		notes:  make(map[int]model.Note),
		nextID: 1,
	}
}

func (s *noteStore) Create(input model.Note) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	note := model.Note{
		ID:        s.nextID,
		Title:     input.Title,
		Content:   input.Content,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.notes[s.nextID] = note
	s.nextID++
}

func (s *noteStore) GetAllNotes() []model.Note {
	s.mu.RLock()
	list := make([]model.Note, 0, len(s.notes))
	for _, n := range s.notes {
		list = append(list, n)
	}
	s.mu.RUnlock()
	return list
}

func (s *noteStore) GetNotesById(id int) (model.Note, error) {
	s.mu.RLock()
	note, exists := s.notes[id]
	s.mu.RUnlock()

	if exists {
		return note, nil
	}
	return note, errors.New("note not found")

}

func (s *noteStore) UpdateNoteById(id int, note model.Note) error {
	s.mu.RLock()
	_, exists := s.notes[id]
	s.mu.RUnlock()

	if !exists {
		return errors.New("note not found")
	}
	note.UpdatedAt = time.Now()
	s.mu.Lock()
	s.notes[id] = note
	s.mu.Unlock()
	return nil

}

func (s *noteStore) DeleteNoteById(id int) error {
	s.mu.RLock()
	_, exists := s.notes[id]
	s.mu.RUnlock()

	if !exists {
		return errors.New("note not found")
	}
	s.mu.Lock()
	delete(s.notes, id)
	s.mu.Unlock()
	return nil

}
