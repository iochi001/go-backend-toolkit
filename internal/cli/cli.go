package cli

import (
	"fmt"
	"os"
	"strconv"

	"go-backend-toolkit/internal/service"
)

type CLI struct {
	noteService *service.NoteService
}

func NewCLI(noteService *service.NoteService) *CLI {
	return &CLI{
		noteService: noteService,
	}
}

func (c *CLI) showHelp() {
	fmt.Println("Go Backend Toolkit - Notes CLI")
	fmt.Println()
	fmt.Println("Available commands:")
	fmt.Println("  help                              Show available commands")
	fmt.Println("  create <title> <content>         Create a new note")
	fmt.Println("  list                              List all notes")
	fmt.Println("  view <id>                         View a note by ID")
	fmt.Println("  update <id> <title> <content>    Update a note by ID")
	fmt.Println("  delete <id>                       Delete a note by ID")
}

func (c *CLI) handleCreate(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: go run . create <title> <content>")
		return
	}

	note, err := c.noteService.CreateNote(args[0], args[1])
	if err != nil {
		fmt.Println("Create error:", err)
		return
	}

	fmt.Println("Note created successfully. ID:", note.ID)
}

func (c *CLI) handleList() {
	result, err := c.noteService.ListNotes()
	if err != nil {
		fmt.Println("Loading error:", err)
		return
	}

	if len(result) == 0 {
		fmt.Println("No notes found.")
		return
	}

	fmt.Println("Your Notes")
	fmt.Println("------------------------------")

	for _, note := range result {
		fmt.Printf("ID:      %d\n", note.ID)
		fmt.Printf("Title:   %s\n", note.Title)
		fmt.Printf("Content: %s\n", note.Content)
		fmt.Println()
	}

	fmt.Println("------------------------------")
	fmt.Printf("Total notes: %d\n", len(result))
}

func (c *CLI) handleView(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: go run . view <id>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid note ID. Please provide a number.")
		return
	}

	note, err := c.noteService.FindNote(id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Note Details")
	fmt.Println("------------------------------")
	fmt.Printf("ID:      %d\n", note.ID)
	fmt.Printf("Title:   %s\n", note.Title)
	fmt.Printf("Content: %s\n", note.Content)
	fmt.Println("------------------------------")
}

func (c *CLI) handleUpdate(args []string) {
	if len(args) < 3 {
		fmt.Println("Usage: go run . update <id> <title> <content>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid note ID. Please provide a number.")
		return
	}

	if err := c.noteService.UpdateNote(id, args[1], args[2]); err != nil {
		fmt.Println("Update error:", err)
		return
	}

	fmt.Println("Note updated successfully. ID:", id)
}

func (c *CLI) handleDelete(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: go run . delete <id>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid note ID. Please provide a number.")
		return
	}

	if err := c.noteService.DeleteNote(id); err != nil {
		fmt.Println("Delete error:", err)
		return
	}

	fmt.Println("Note deleted successfully. ID:", id)
}

func (c *CLI) Run() {
	if len(os.Args) < 2 {
		c.showHelp()
		return
	}

	command := os.Args[1]

	switch command {
	case "help":
		c.showHelp()
	case "create":
		c.handleCreate(os.Args[2:])
	case "list":
		c.handleList()
	case "view":
		c.handleView(os.Args[2:])
	case "update":
		c.handleUpdate(os.Args[2:])
	case "delete":
		c.handleDelete(os.Args[2:])
	default:
		fmt.Println("Unknown command:", command)
		c.showHelp()
	}
}
