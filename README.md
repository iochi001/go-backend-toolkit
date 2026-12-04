# Go Backend Toolkit

A command-line notes management application written in Go, designed to demonstrate fundamental backend engineering principles, layered architecture, dependency injection, persistent storage, and automated testing.

The project uses the Go standard library without external runtime dependencies. It serves as a practical foundation for developing maintainable, testable, and extensible backend applications.

## Project Status

The core implementation is complete and has passed automated testing, static analysis, and executable build verification.

| Quality Check              | Status           |
| -------------------------- | ---------------- |
| Core CRUD functionality    | Passed           |
| Automated tests            | Passed           |
| Overall statement coverage | 92.8%            |
| Static analysis (`go vet`) | Passed           |
| Executable build           | Passed           |
| Production readiness       | Learning project |

## Features

- Create, retrieve, update, and delete notes.
- List all notes in ascending order by ID.
- Automatically generate note identifiers.
- Validate note titles and content.
- Persist notes using JSON file storage.
- Support interchangeable repository implementations.
- Provide in-memory storage for isolated testing.
- Handle missing files, malformed JSON, and filesystem errors.
- Provide a command-line interface with help messages and input validation.
- Support comprehensive automated testing.

## Technology Stack

| Technology          | Purpose                          |
| ------------------- | -------------------------------- |
| Go                  | Application programming language |
| Go standard library | Application functionality        |
| JSON                | Persistent data serialization    |
| Go testing package  | Automated testing                |
| Go coverage tools   | Statement coverage analysis      |
| Go vet              | Static code analysis             |
| Git                 | Version control                  |
| GitHub              | Remote source code hosting       |

The application was developed and verified on Fedora Linux using an x86-64 architecture.

## Getting Started

### Prerequisites

- Go installed on your system, using a version compatible with the project's `go.mod` file.
- Git installed for cloning the repository.
- A terminal or command-line environment.

Verify your installation:

```bash
go version
git --version
```

### Installation

Clone the repository:

```bash
git clone https://github.com/iochi001/go-backend-toolkit.git
```

Navigate to the project directory:

```bash
cd go-backend-toolkit
```

Verify the application:

```bash
go run . help
```

No external database, configuration file, or third-party Go dependency is required.

## Usage

### Display available commands

```bash
go run . help
```

### Create a note

```bash
go run . create "Learning Go" "Understanding backend development"
```

Example output for an empty repository:

```text
Note created successfully. ID: 1
```

### List all notes

```bash
go run . list
```

Example output:

```text
Your Notes
------------------------------
ID:      1
Title:   Learning Go
Content: Understanding backend development

------------------------------
Total notes: 1
```

### View a note

```bash
go run . view 1
```

### Update a note

```bash
go run . update 1 "Learning Backend Development" "Understanding service layers"
```

### Delete a note

```bash
go run . delete 1
```

### Command Reference

| Command                         | Description                |
| ------------------------------- | -------------------------- |
| `help`                          | Display available commands |
| `create <title> <content>`      | Create a new note          |
| `list`                          | List all stored notes      |
| `view <id>`                     | Retrieve a note by ID      |
| `update <id> <title> <content>` | Update an existing note    |
| `delete <id>`                   | Delete an existing note    |

Arguments containing spaces must be enclosed in quotation marks.

Note identifiers in the examples are illustrative. Use the `list` command to identify notes in your own repository.

## Building the Application

Create a directory for compiled executables:

```bash
mkdir -p bin
```

Build the application:

```bash
go build -o bin/notes .
```

Execute the compiled application:

```bash
./bin/notes help
./bin/notes list
```

A compatible compiled executable can run without requiring the Go compiler to be installed on the destination machine.

The verified Linux x86-64 executable is approximately 4 MB and is statically linked.

## Project Structure

```text
go-backend-toolkit/
├── .gitignore
├── README.md
├── go.mod
├── main.go
├── internal/
│   ├── cli/
│   │   ├── cli.go
│   │   └── cli_test.go
│   ├── notes/
│   │   ├── notes.go
│   │   └── notes_test.go
│   ├── service/
│   │   ├── note_service.go
│   │   ├── note_service_test.go
│   │   ├── note_service_unit_test.go
│   │   └── repository.go
│   └── storage/
│       ├── storage.go
│       ├── storage_test.go
│       ├── json_repository.go
│       ├── json_repository_test.go
│       ├── memory_repository.go
│       └── memory_repository_test.go
├── bin/                 # Generated executable directory
├── notes.json           # Runtime application data
└── coverage.out         # Generated coverage report
```

Generated executables, runtime data, and coverage reports are excluded from version control.

## Application Architecture

The application follows a layered architecture with clearly defined responsibilities and dependencies.

```mermaid
flowchart TD
    User[Command-line User] --> CLI[CLI Layer]
    Main[Composition Root - main.go] --> CLI
    Main --> Service
    Main --> JSON

    CLI --> Service[Service Layer]
    Service --> Domain[Domain Logic]
    Service --> Repository[NoteRepository Interface]

    JSON[JSON Repository] -. Implements .-> Repository
    Memory[Memory Repository] -. Implements .-> Repository

    JSON --> File[(JSON File)]
    Memory --> Map[(In-memory Map)]
```

The solid arrows represent application usage or dependency construction. The dashed arrows represent interface implementation relationships.

### Composition Root

**Location:** `main.go`

Responsible for:

- Creating the concrete repository.
- Constructing the application service.
- Injecting dependencies into the CLI.
- Passing command-line arguments to the application.
- Configuring the output destination.

The composition root connects the application's components without containing business logic.

### Presentation Layer

**Location:** `internal/cli/`

Responsible for:

- Processing command-line arguments.
- Dispatching commands to appropriate handlers.
- Validating command argument requirements.
- Formatting application output.
- Communicating errors and success messages.

The CLI delegates application operations to the service layer rather than directly manipulating storage.

### Service Layer

**Location:** `internal/service/`

Responsible for:

- Coordinating application workflows.
- Generating note identifiers.
- Retrieving and sorting notes.
- Invoking domain operations.
- Loading and saving application data.
- Propagating repository errors.

The service layer depends on a repository interface rather than a concrete storage implementation.

### Domain Layer

**Location:** `internal/notes/`

Responsible for:

- Defining the note data model.
- Validating note titles and content.
- Enforcing note creation rules.
- Retrieving, updating, and deleting notes.
- Detecting duplicate and nonexistent note identifiers.

The domain layer is independent of the CLI and filesystem storage.

### Storage Layer

**Location:** `internal/storage/`

Responsible for:

- Serializing and deserializing notes.
- Reading and writing JSON files.
- Implementing persistent storage.
- Implementing in-memory storage.
- Handling filesystem and decoding errors.

## Data Model

A note is represented using the following Go struct:

```go
type Note struct {
    ID      int
    Title   string
    Content string
}
```

| Field     | Type     | Description                                          |
| --------- | -------- | ---------------------------------------------------- |
| `ID`      | `int`    | Unique identifier within the current note collection |
| `Title`   | `string` | Note title                                           |
| `Content` | `string` | Note content                                         |

### Business Rules

- Note titles cannot be empty or contain only whitespace.
- Note content cannot be empty or contain only whitespace.
- Duplicate identifiers are rejected during creation.
- Updating a note preserves its existing identifier.
- Retrieving, updating, or deleting a nonexistent note returns an error.
- New identifiers are generated from the highest existing identifier plus one.

## Repository Pattern

The application defines a storage abstraction through the `NoteRepository` interface:

```go
type NoteRepository interface {
    Load() (map[int]notes.Note, error)
    Save(noteStore map[int]notes.Note) error
}
```

This interface allows the service layer to operate independently of the underlying storage mechanism.

### JSON Repository

The JSON repository provides persistent filesystem storage.

Its responsibilities include:

- Loading notes from a JSON file.
- Saving the complete note collection.
- Returning an initialized empty collection when the file does not exist.
- Normalizing JSON `null` into an initialized empty collection.
- Returning errors for malformed JSON and filesystem failures.

### Memory Repository

The memory repository stores notes in an in-memory Go map.

Its responsibilities include:

- Providing isolated application state.
- Supporting fast automated tests.
- Preventing unintended map mutation through defensive copying.
- Allowing independent repository instances.

Data stored in the memory repository does not persist after the application terminates.

## Dependency Injection

Dependencies are supplied through constructors rather than created internally by application components.

```go
repository := storage.NewJSONRepository("notes.json")
noteService := service.NewNoteService(repository)
app := cli.NewCLI(noteService, os.Stdout)

app.Run(os.Args[1:])
```

This design provides several benefits:

- Reduced coupling between components.
- Interchangeable storage implementations.
- Improved testability.
- Clear dependency ownership.
- Easier component maintenance.

The CLI accepts an `io.Writer`, allowing output to be directed to either the terminal or an in-memory buffer during testing.

## Data Persistence

The application stores notes in a file named `notes.json` within the current working directory.

The file is created when notes are successfully saved.

Example storage format:

```json
{
  "1": {
    "ID": 1,
    "Title": "Learning Go",
    "Content": "Understanding backend development"
  },
  "2": {
    "ID": 2,
    "Title": "Backend Architecture",
    "Content": "Understanding service layers"
  }
}
```

The outer JSON object represents the note collection, with identifiers serving as keys.

The runtime data file is excluded from Git to prevent application data from being accidentally committed.

## Error Handling

The application uses Go's explicit error-handling model.

Errors are returned by lower-level components and propagated through the service layer to the CLI.

Handled scenarios include:

- Invalid command arguments.
- Invalid note identifiers.
- Empty or whitespace-only note fields.
- Duplicate note identifiers.
- Nonexistent notes.
- Malformed JSON files.
- Filesystem read and write failures.
- Repository loading and saving failures.

When loading existing data fails, the service stops the operation instead of continuing with an empty collection and potentially overwriting existing data.

## Testing

The project includes automated tests for the domain, service, storage, and CLI layers.

### Run All Tests

```bash
go test ./...
```

### Run Tests Without Cached Results

```bash
go test -count=1 ./...
```

### Run Tests With Verbose Output

```bash
go test -v ./...
```

### Run Individual Package Tests

```bash
go test -v ./internal/notes
go test -v ./internal/service
go test -v ./internal/storage
go test -v ./internal/cli
```

### Testing Strategies

The test suite demonstrates:

- Unit testing.
- Integration testing.
- Table-driven testing.
- Named subtests.
- Arrange, Act, Assert testing.
- Dependency injection.
- Test doubles.
- State verification.
- Output verification.
- Interaction testing.
- Fault injection.
- Temporary filesystem isolation.

### Test Doubles

The project uses several types of test doubles:

| Test Double | Purpose                                                   |
| ----------- | --------------------------------------------------------- |
| Fake        | In-memory repository providing working storage behaviour  |
| Stub        | Repository returning predetermined errors                 |
| Spy         | Repository recording method calls and simulating failures |

These techniques allow application behaviour to be tested without relying on production infrastructure.

## Test Coverage

The final recorded statement coverage is **92.8%**.

| Package            | Statement Coverage |
| ------------------ | -----------------: |
| `internal/cli`     |              90.7% |
| `internal/notes`   |              96.2% |
| `internal/service` |             100.0% |
| `internal/storage` |              97.1% |
| Main package       |               0.0% |
| **Overall**        |          **92.8%** |

Coverage improved from an initial measurement of 81.5% to 92.8%, representing an increase of 11.3 percentage points.

The main package is not directly exercised by the automated test suite. Its dependency construction and executable behaviour were verified manually.

Coverage is measured using Go's default package-level statement coverage configuration. High coverage does not guarantee the absence of bugs or complete verification of all possible execution paths.

### Generate Coverage Information

```bash
go test -cover ./...
```

### Generate a Coverage Profile

```bash
go test -count=1 -coverprofile=coverage.out ./...
```

### Display Function-Level Coverage

```bash
go tool cover -func=coverage.out
```

### Display an HTML Coverage Report

```bash
go tool cover -html=coverage.out
```

## Code Quality

The project uses Go's built-in development tools to maintain code quality.

### Formatting

```bash
go fmt ./...
```

### Static Analysis

```bash
go vet ./...
```

### Compilation Verification

```bash
go build ./...
```

### Recommended Verification Workflow

```bash
go fmt ./...
go vet ./...
go test -count=1 ./...
go test -cover ./...
go build -o bin/notes .
```

All automated tests, static analysis checks, and executable build checks passed during the final project verification.

## Engineering Principles

The implementation demonstrates the following software engineering principles:

- Separation of concerns.
- Single responsibility principle.
- Dependency inversion principle.
- Dependency injection.
- Programming against interfaces.
- Encapsulation.
- Repository pattern.
- Composition root.
- Defensive copying.
- Explicit error handling.
- Reusable test helpers.
- Don't Repeat Yourself (DRY).

These principles provide a foundation for developing larger backend systems without introducing unnecessary architectural complexity into this project.

## Known Limitations

This application is an educational backend engineering project and is not intended for production deployment.

### Concurrency

The application does not implement synchronization or inter-process locking.

Multiple simultaneous operations against the same JSON file may result in race conditions, lost updates, or corrupted data.

The in-memory repository is also not designed for concurrent access.

### Non-Atomic File Writes

JSON data is written directly to the storage file.

An interrupted write, application crash, or system failure may leave the file incomplete or corrupted.

The application does not implement atomic file replacement, transactional persistence, or guaranteed crash durability.

### Scalability

Every repository load retrieves the complete note collection, and every save serializes the complete collection.

This design is appropriate for small datasets but becomes inefficient as the volume of data increases.

There is no pagination, indexing, database-level filtering, or query optimization.

### Identifier Generation

New identifiers are calculated using the highest currently stored identifier plus one.

Deleting the note with the highest identifier may cause that identifier to be reused.

Identifiers are not globally unique or guaranteed to increase monotonically across deletions.

### Data Integrity

Application-level validation is applied during normal creation and update operations.

However, loading existing JSON data does not comprehensively validate every stored record or verify that map keys match the identifiers inside individual notes.

Syntactically valid JSON containing inconsistent data may therefore be accepted.

### Data Recovery

The application detects malformed JSON but does not provide automatic repair, backup management, version history, or disaster recovery.

Recovery from corrupted files requires manual intervention.

### Storage Configuration

The storage filename is currently hardcoded as `notes.json`.

The file location depends on the directory from which the application is executed.

There is no environment-based configuration or custom storage path command-line option.

### Security

The application does not implement:

- Authentication.
- Authorization.
- Encryption at rest.
- Multi-user access control.
- Audit logging.

Notes are stored as plaintext JSON. Sensitive or confidential information should not be stored using this application.

### Command-Line Behaviour

The CLI does not provide comprehensive process exit codes for failed operations.

Error messages and normal output use the same output writer rather than separate standard output and standard error streams.

Some commands accept additional arguments without rejecting them.

Output-writing errors are not explicitly handled.

### Observability

The application does not provide structured logging, metrics, tracing, monitoring, or health checks.

### Network Access

The application is accessible through a local command-line interface only.

It does not expose HTTP endpoints, REST APIs, or remote access capabilities.

### Testing Scope

Although statement coverage is high, the test suite does not comprehensively verify:

- Concurrent access.
- Crash recovery.
- Every possible filesystem failure.
- Every malformed or inconsistent storage record.
- Operating-system-level process exit behaviour.
- Performance under large datasets.

These limitations are intentionally documented to distinguish a successful learning implementation from a production-ready backend system.

## Future Improvements

Potential extensions include:

- HTTP servers and REST API endpoints.
- PostgreSQL-backed persistence.
- Record-level repository operations.
- Database-generated identifiers.
- Database migrations and transactions.
- Concurrency-safe storage.
- Atomic file writes.
- Configurable application settings.
- Structured logging and monitoring.
- Authentication and authorization.
- Automated CI/CD pipelines.
- Containerization using Docker.
- Backup and recovery mechanisms.
- Performance and load testing.

These capabilities are outside the current project scope and represent subsequent backend engineering learning objectives.

## Contributing

This repository is primarily a personal backend engineering learning project.

When extending the application:

1. Create a dedicated branch for the proposed change.
2. Maintain the existing separation of responsibilities.
3. Add or update relevant automated tests.
4. Format the source code.
5. Run static analysis and the complete test suite.
6. Use clear and descriptive Git commit messages.
7. Submit changes for review where applicable.

## License

No open-source license is currently specified. Reuse, modification, and distribution are subject to applicable copyright law until an explicit license is added.

## Learning Objectives

This project establishes practical experience with:

- Go programming fundamentals.
- Structs, methods, maps, slices, and interfaces.
- Error handling and validation.
- JSON serialization and filesystem operations.
- Command-line application development.
- Layered backend architecture.
- Dependency injection and inversion.
- Unit and integration testing.
- Test doubles and failure simulation.
- Statement coverage analysis.
- Static code analysis.
- Executable compilation.
- Git-based development workflows.

The project provides a foundation for progressing into HTTP services, REST APIs, relational databases, distributed systems, and production backend engineering.
