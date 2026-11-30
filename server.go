package main

import (
	"fmt"
	"log"
	"myCode/controller"
	"myCode/repository"
	"myCode/service"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	noteRepo := repository.NewNoteRepository()

	noteService := service.NewNotesService(noteRepo)

	noteController := controller.NewNotesController(noteService)

	mux.HandleFunc("POST /notes", noteController.CreateNote)
	mux.HandleFunc("GET /notes", noteController.GetAllNotes)
	mux.HandleFunc("GET /notes/{id}", noteController.GetNoteById)
	mux.HandleFunc("PUT /notes/{id}", noteController.UpdateNoteById)
	mux.HandleFunc("DELETE /notes/{id}", noteController.DeletetNoteById)

	fmt.Println("Server listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}
