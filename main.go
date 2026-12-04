package main

import (
	"go-backend-toolkit/internal/cli"
	"go-backend-toolkit/internal/service"
	"go-backend-toolkit/internal/storage"
)

func main() {
	repository := storage.NewJSONRepository("notes.json")

	noteService := service.NewNoteService(repository)

	app := cli.NewCLI(noteService)

	app.Run()
}
