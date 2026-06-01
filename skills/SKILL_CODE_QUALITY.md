# SKILL: Code Quality Standards
**ID:** SKILL_CODE_QUALITY | **Version:** 1.1.0

> Governs code organization, naming, patterns, and the self-review checklist.
> Applied during Steps 4 and 7 of every Build Unit.

---

## Organization principles

### One concern per file
A file does exactly one thing. Name it after that one thing.

```
✓ engine.go           — runs quiz sessions
✓ scoring.go          — calculates scores
✓ session.go          — manages session lifecycle

✗ utils.go            — contains "everything else"
✗ helpers.go          — a grab-bag of unrelated functions
```

### File length limits
- Source files: **300 lines max**
- Test files: **400 lines max** (tests are naturally verbose)
- If a file exceeds the limit, it has more than one concern — split it

### Function length limits
- **40 lines max.** A function longer than 40 lines is doing too many things.
- Extract named helpers — a well-named helper is better than an inline comment.

### Folder structure mirrors domain, not file type
```
✓ internal/
    quiz/engine.go          ← grouped by domain (quiz)
    quiz/scoring.go
    cli/root.go
    cli/quiz_cmd.go

✗ internal/
    controllers/            ← grouped by file type (anti-pattern)
    models/
    helpers/
    utils/
```

---

## Naming conventions

| Category | Convention | Example |
|---|---|---|
| Files | `snake_case.go` | `quiz_engine.go` |
| Directories | `lowercase` | `internal/quiz/` |
| Exported functions | `PascalCase` | `RunQuiz()` |
| Unexported functions | `camelCase` | `loadQuestions()` |
| Variables | `camelCase` | `questionCount` |
| Constants | `PascalCase` | `DefaultQuestionCount` |
| Types/structs | `PascalCase` | `QuizOptions` |
| Interfaces | `PascalCase` + `er` suffix | `QuestionStorer` |
| DB columns | `snake_case` | `question_text` |
| Error vars | `Err` prefix | `ErrQuestionNotFound` |
| Boolean returns | `is/has/can` prefix | `isCorrect()`, `hasMore()` |

---

## Go patterns

### Use sentinel errors over exception-like types
```go
var (
  ErrQuestionNotFound = errors.New("question not found")
  ErrSessionComplete  = errors.New("session already complete")
  ErrNoQuestions      = errors.New("no questions match filters")
)

// Usage
func AnswerQuestion(id string, selected []int) error {
  if !session.Has(id) {
    return fmt.Errorf("%w: %s", ErrQuestionNotFound, id)
  }
  return nil
}
```

### Guard clauses early, return early
```go
func (e *Engine) StartSession(mode string, count int) (*Session, error) {
  if count < 1 || count > 200 {
    return nil, fmt.Errorf("count must be 1-200, got %d", count)
  }

  questions, err := e.loadQuestions()
  if err != nil {
    return nil, fmt.Errorf("load questions: %w", err)
  }

  if len(questions) == 0 {
    return nil, ErrNoQuestions
  }

  return e.buildSession(mode, questions), nil
}
```

### Accept interfaces, return structs
```go
// Accept interface for testability
type QuestionStore interface {
  GetPublished(blueprint string, domains []string, limit int) ([]Question, error)
}

// Return concrete struct
func NewEngine(store QuestionStore) *Engine {
  return &Engine{store: store}
}
```

### Never swallow errors
```go
// Correct
line, err := reader.ReadString('\n')
if err != nil {
  return "", fmt.Errorf("read input: %w", err)
}

// Wrong — silent discard
line, _ := reader.ReadString('\n')
```

### Use table-driven tests
```go
func TestCalculateScore(t *testing.T) {
  tests := []struct {
    name    string
    correct int
    total   int
    want    float64
    wantErr bool
  }{
    {name: "perfect score", correct: 10, total: 10, want: 100.0},
    {name: "half score",    correct: 5,  total: 10, want: 50.0},
    {name: "zero total",    correct: 0,  total: 0,  wantErr: true},
  }
  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      got, err := CalculateScore(tt.correct, tt.total)
      if tt.wantErr && err == nil {
        t.Error("expected error, got nil")
      }
      if !tt.wantErr && got != tt.want {
        t.Errorf("got %f, want %f", got, tt.want)
      }
    })
  }
}
```

---

## Import organization (enforced by goimports)

```go
// 1. Standard library
import (
  "database/sql"
  "errors"
  "fmt"
)

// 2. External packages
import (
  "github.com/spf13/cobra"
)

// 3. Internal packages
import (
  "github.com/yourusername/cisco-quiz/internal/db"
)
```

---

## Self-review checklist (Step 7)

```
GO
[ ] compiles cleanly — `go build ./...`
[ ] no exported symbols without doc comments
[ ] all errors handled (not discarded with `_`)
[ ] all functions ≤ 40 lines
[ ] all files ≤ 300 lines

STRUCTURE
[ ] each file has exactly one concern
[ ] folder structure mirrors domain, not file type
[ ] no package cycled imports

NAMING
[ ] exported = PascalCase, unexported = camelCase
[ ] files = snake_case.go
[ ] boolean returns = is/has/can prefix
[ ] error vars = Err prefix

PATTERNS
[ ] sentinel errors over exception types
[ ] guard clauses early, return early
[ ] no discarding errors with `_`
[ ] no panics in production code
[ ] no hardcoded config values

IMPORTS
[ ] goimports formatting enforced
[ ] no unused imports
[ ] no package cycles

QUALITY
[ ] all tests pass (`go test ./...`)
[ ] no commented-out code
[ ] all TODOs have issue references
[ ] godoc complete on all exported symbols
```
