package main

import (
	"os"

	"go-backend-toolkit/internal/cli"
	"go-backend-toolkit/internal/service"
	"go-backend-toolkit/internal/storage"
)

func main() {
	repository := storage.NewJSONRepository("notes.json")

	noteService := service.NewNoteService(repository)

	app := cli.NewCLI(noteService, os.Stdout)

	app.Run(os.Args[1:])
}
