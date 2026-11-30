package service

import (
	"myCode/model"
	"myCode/repository"
)

type NoteService interface {
	Create(model.Note)
	GetAllNotes() []model.Note
	GetNotesById(int) (model.Note, error)
	UpdateNoteById(int, model.Note) error
	DeleteNoteById(int) error
}

type noteService struct {
	noteRepo repository.NotesRepository
}

func NewNotesService(noteRepo repository.NotesRepository) NoteService {
	return &noteService{
		noteRepo: noteRepo,
	}
}

func (ns *noteService) Create(note model.Note) {
	ns.noteRepo.Create(note)
}

func (ns *noteService) GetAllNotes() []model.Note {
	return ns.noteRepo.GetAllNotes()
}

func (ns *noteService) GetNotesById(id int) (model.Note, error) {
	return ns.noteRepo.GetNotesById(id)
}

func (ns *noteService) UpdateNoteById(id int, note model.Note) error {
	return ns.noteRepo.UpdateNoteById(id, note)
}

func (ns *noteService) DeleteNoteById(id int) error {
	return ns.noteRepo.DeleteNoteById(id)
}
