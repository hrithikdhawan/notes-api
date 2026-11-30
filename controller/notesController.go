package controller

import (
	"encoding/json"
	"myCode/model"
	"myCode/service"
	"net/http"
	"strconv"
)

type NotesController struct {
	service service.NoteService
}

func NewNotesController(ns service.NoteService) *NotesController {
	return &NotesController{service: ns}
}

func (nc *NotesController) CreateNote(w http.ResponseWriter, r *http.Request) {
	input := model.Note{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}
	if input.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}

	nc.service.Create(input)
	writeJSON(w, http.StatusCreated, nil)
}

func (nc *NotesController) GetAllNotes(w http.ResponseWriter, r *http.Request) {
	allNotes := nc.service.GetAllNotes()
	writeJSON(w, http.StatusOK, allNotes)
}

func (nc *NotesController) GetNoteById(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid note ID"})
		return
	}
	note, err := nc.service.GetNotesById(id)

	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (nc *NotesController) UpdateNoteById(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid note ID"})
		return
	}

	input := model.Note{}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}
	if input.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}
	err = nc.service.UpdateNoteById(id, input)

	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (nc *NotesController) DeletetNoteById(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid note ID"})
		return
	}
	err = nc.service.DeleteNoteById(id)

	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
