package cli

import (
	"fmt"
	"io"
	"strconv"

	"go-backend-toolkit/internal/service"
)

type CLI struct {
	noteService *service.NoteService
	output      io.Writer
}

func NewCLI(noteService *service.NoteService, output io.Writer) *CLI {
	return &CLI{
		noteService: noteService,
		output:      output,
	}
}

func (c *CLI) showHelp() {
	fmt.Fprintln(c.output, "Go Backend Toolkit - Notes CLI")
	fmt.Fprintln(c.output)
	fmt.Fprintln(c.output, "Available commands:")
	fmt.Fprintln(c.output, "  help                              Show available commands")
	fmt.Fprintln(c.output, "  create <title> <content>         Create a new note")
	fmt.Fprintln(c.output, "  list                              List all notes")
	fmt.Fprintln(c.output, "  view <id>                         View a note by ID")
	fmt.Fprintln(c.output, "  update <id> <title> <content>    Update a note by ID")
	fmt.Fprintln(c.output, "  delete <id>                       Delete a note by ID")
}

func (c *CLI) handleCreate(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(c.output, "Usage: go run . create <title> <content>")
		return
	}

	note, err := c.noteService.CreateNote(args[0], args[1])
	if err != nil {
		fmt.Fprintln(c.output, "Create error:", err)
		return
	}

	fmt.Fprintln(c.output, "Note created successfully. ID:", note.ID)
}

func (c *CLI) handleList() {
	result, err := c.noteService.ListNotes()
	if err != nil {
		fmt.Fprintln(c.output, "Loading error:", err)
		return
	}

	if len(result) == 0 {
		fmt.Fprintln(c.output, "No notes found.")
		return
	}

	fmt.Fprintln(c.output, "Your Notes")
	fmt.Fprintln(c.output, "------------------------------")

	for _, note := range result {
		fmt.Fprintf(c.output, "ID:      %d\n", note.ID)
		fmt.Fprintf(c.output, "Title:   %s\n", note.Title)
		fmt.Fprintf(c.output, "Content: %s\n", note.Content)
		fmt.Fprintln(c.output)
	}

	fmt.Fprintln(c.output, "------------------------------")
	fmt.Fprintf(c.output, "Total notes: %d\n", len(result))
}

func (c *CLI) handleView(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(c.output, "Usage: go run . view <id>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintln(c.output, "Invalid note ID. Please provide a number.")
		return
	}

	note, err := c.noteService.FindNote(id)
	if err != nil {
		fmt.Fprintln(c.output, "Error:", err)
		return
	}

	fmt.Fprintln(c.output, "Note Details")
	fmt.Fprintln(c.output, "------------------------------")
	fmt.Fprintf(c.output, "ID:      %d\n", note.ID)
	fmt.Fprintf(c.output, "Title:   %s\n", note.Title)
	fmt.Fprintf(c.output, "Content: %s\n", note.Content)
	fmt.Fprintln(c.output, "------------------------------")
}

func (c *CLI) handleUpdate(args []string) {
	if len(args) < 3 {
		fmt.Fprintln(c.output, "Usage: go run . update <id> <title> <content>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintln(c.output, "Invalid note ID. Please provide a number.")
		return
	}

	if err := c.noteService.UpdateNote(id, args[1], args[2]); err != nil {
		fmt.Fprintln(c.output, "Update error:", err)
		return
	}

	fmt.Fprintln(c.output, "Note updated successfully. ID:", id)
}

func (c *CLI) handleDelete(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(c.output, "Usage: go run . delete <id>")
		return
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Fprintln(c.output, "Invalid note ID. Please provide a number.")
		return
	}

	if err := c.noteService.DeleteNote(id); err != nil {
		fmt.Fprintln(c.output, "Delete error:", err)
		return
	}

	fmt.Fprintln(c.output, "Note deleted successfully. ID:", id)
}

func (c *CLI) Run(args []string) {
	if len(args) == 0 {
		c.showHelp()
		return
	}

	command := args[0]

	switch command {
	case "help":
		c.showHelp()
	case "create":
		c.handleCreate(args[1:])
	case "list":
		c.handleList()
	case "view":
		c.handleView(args[1:])
	case "update":
		c.handleUpdate(args[1:])
	case "delete":
		c.handleDelete(args[1:])
	default:
		fmt.Fprintln(c.output, "Unknown command:", command)
		c.showHelp()
	}
}
