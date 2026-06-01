# SKILL: Testing Protocol
**ID:** SKILL_TESTING | **Version:** 1.1.0

> Governs all testing standards, patterns, and requirements across the project.
> Applied during Step 5 of every Build Unit.

---

## Testing philosophy

Tests are **specifications, not verifications.** A test written after the code is a confirmation test. Tests written alongside the interface design are specifications that describe the contract the code must honour.

Rule: **write the test structure in Step 3 (DESIGN). Fill in the bodies in Step 5 (TEST).**

---

## Test types and their scope

| Type | Tool | Scope | Required? |
|---|---|---|---|
| Unit | `testing` + `testify` | Single function/struct | Always |
| Integration | `testing` + `testify` | Module + SQLite | For services |
| CLI | `testing` + `testify` | Full command execution | For every command |

---

## File conventions

```
internal/
├── quiz/
│   ├── engine.go
│   └── engine_test.go       ← unit tests next to source
├── quiz/
│   ├── scoring.go
│   └── scoring_test.go
└── cli/
    ├── quiz_cmd.go
    └── quiz_cmd_test.go      ← CLI integration tests
```

---

## Unit test structure

```go
package quiz

import (
  "testing"
  "github.com/stretchr/testify/assert"
  "github.com/stretchr/testify/require"
)

func TestRunQuiz(t *testing.T) {
  // Setup: create mock store
  store := NewMockStore()

  tests := []struct {
    name    string
    domain  string
    count   int
    wantErr bool
  }{
    {name: "valid domain",      domain: "Network Fundamentals", count: 10},
    {name: "no questions",      domain: "Empty Domain",         count: 10, wantErr: true},
    {name: "zero count",        domain: "Network Fundamentals", count: 0,  wantErr: true},
    {name: "over max count",    domain: "Network Fundamentals", count: 500, wantErr: true},
  }

  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      engine := NewEngine(store)
      session, err := engine.StartSession("practice", "v1.1", "default", []string{tt.domain}, tt.count)

      if tt.wantErr {
        assert.Error(t, err)
        return
      }
      require.NoError(t, err)
      assert.Equal(t, tt.count, session.TotalCount)
      assert.Equal(t, 0, session.CurrentIdx)
    })
  }
}
```

---

## Coverage requirements

```makefile
# Makefile target
test-coverage:
  go test ./... -coverprofile=coverage.out -covermode=count
  go tool cover -html=coverage.out -o coverage.html
```

**Minimum thresholds:**
- Lines: 80%
- Functions: 90%
- Branches: 75%

**Coverage gate is enforced in CI.**

---

## Mocking rules

- **Mock at the boundary.** Mock external I/O (database, file system). Never mock the unit under test.
- **Use interfaces** for mocking — accept `QuestionStore`, pass `sqliteStore` in production, `mockStore` in tests.

```go
// Correct: mock the external boundary via interface
type QuestionStore interface {
  GetPublished(blueprint string, domains []string, limit int) ([]Question, error)
}

type mockStore struct {
  questions []Question
  err       error
}

func (m *mockStore) GetPublished(blueprint string, domains []string, limit int) ([]Question, error) {
  return m.questions, m.err
}

// Wrong: mock the unit under test — this is not a real test
// (can't be done in Go without monkey-patching, which is a code smell)
```

---

## Test data management

- Use `testdata/` directory for fixture files (Go convention)
- Use factory functions for complex structs — never build them inline
- Use real types from the project — never cast to `interface{}`

```go
// internal/quiz/testdata/fixtures.go
func makeQuestion(overrides ...func(*Question)) Question {
  q := Question{
    ID:           "test_001",
    QuestionText: "What is a default gateway?",
    QuestionType: "single",
    Choices:      []Choice{{ID: "a", Text: "Routes between networks"}, {ID: "b", Text: "Assigns IPs"}},
    CorrectIndices: []int{0},
    Explanation:  "A default gateway routes packets...",
    Difficulty:   "easy",
    Domain:       "Network Fundamentals",
  }
  for _, o := range overrides {
    o(&q)
  }
  return q
}
```

---

## Running tests

```bash
# All tests
go test ./...

# Verbose
go test ./... -v

# Specific package
go test ./internal/quiz/...

# Specific test
go test ./internal/quiz/... -run TestCalculateScore

# Coverage
go test ./... -coverprofile=coverage.out

# Race detection
go test ./... -race
```

---

## What a failing test tells you

A failing test is **always** one of these situations:

1. **The implementation is wrong** → fix the implementation
2. **The test expectation is wrong** → fix the test (and document why)
3. **The interface contract changed** → go back to DESIGN, update interface, update all consumers
4. **The test depends on a flaky external resource** → mock the boundary properly

**Never delete a failing test. Never use `t.Skip()` without a linked issue.**
