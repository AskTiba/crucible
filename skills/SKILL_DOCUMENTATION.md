# SKILL: Documentation Standards
**ID:** SKILL_DOCUMENTATION | **Version:** 1.1.0

> Governs all documentation: code-level (godoc), package READMEs,
> architectural records, changelogs, and error logs.
> Applied during Step 6 of every Build Unit.

---

## Documentation hierarchy

```
Level 1 — Code (godoc)                ← lives in source files
Level 2 — Package (README.md)         ← lives at project root
Level 3 — Architecture (ADR)          ← lives in docs/ARCHITECTURE.md
Level 4 — Progress (PROGRESS)         ← lives in docs/PROGRESS.md
Level 5 — Errors (ERROR_LOG)          ← lives in docs/ERROR_LOG.md
Level 6 — Changelog (CHANGELOG)       ← lives at project root
```

---

## Level 1 — Godoc standards

### Required on every exported function
```go
// RunQuiz starts a practice quiz session for the specified domains.
//
// Questions are drawn from the database, shuffled using Fisher-Yates,
// and weighted by exam domain percentage if multiple domains selected.
//
// Parameters:
//   - mode: "practice", "exam", or "review"
//   - blueprint: "v1.1" or "v2.0"
//   - domains: exam domains to include (empty = all)
//   - count: number of questions (1-200)
//
// Returns a Session with the question order and initial state.
//
// Errors:
//   - ErrNoQuestions if no published questions match the filters
//   - ErrInvalidCount if count is outside 1-200
func (e *Engine) StartSession(mode, blueprint, profile string, domains []string, count int) (*Session, error) {
```

### Required on every exported type
```go
// Session manages the lifecycle of a single quiz session.
//
// Holds the question order (post-shuffle), current position,
// answer history, and timing information. Supports pause/resume
// via serialization of the ResumeState field.
type Session struct {
  ID           string
  Mode         string
  Questions    []string  // question IDs in display order
  CurrentIdx   int
  CorrectCount int
  // ...
}
```

### Required on package-level constants
```go
// DefaultQuestionCount is the number of questions in a standard practice session.
const DefaultQuestionCount = 20

// PassThreshold is the minimum score (out of 100) required to pass.
const PassThreshold = 82.5
```

### Not required (don't over-document)
- Unexported functions (use clear naming instead)
- Test files (test names are the documentation)
- Self-explanatory helpers: `func min(a, b int) int`

---

## Level 2 — README standards

The project root `README.md` documents the CLI tool:

```markdown
# cisco-quiz

Premium CLI quiz game for Cisco certification exam prep.

## Installation

\`\`\`bash
# Download the latest binary
curl -L https://github.com/.../cisco-quiz -o /usr/local/bin/cisco-quiz
chmod +x /usr/local/bin/cisco-quiz
\`\`\`

## Usage

\`\`\`bash
# Start a practice quiz
cisco-quiz quiz

# Full exam simulation
cisco-quiz exam

# View progress
cisco-quiz progress

# Review missed questions
cisco-quiz review
\`\`\`

## Development

\`\`\`bash
make build          # build for current platform
make test           # run all tests
make lint           # golangci-lint
make build-all      # cross-compile for all platforms
\`\`\`
```

---

## Level 3 — Architecture Decision Records (ADR)

Every significant technical decision is recorded in `docs/ARCHITECTURE.md`.

### ADR format
```markdown
## ADR-003: Go with modernc.org/sqlite

**Date:** 2026-06-02
**Status:** Accepted

### Context
A CLI tool needs embedded storage. Must be zero-config for end users,
single binary, no runtime dependencies.

### Decision
Use Go with modernc.org/sqlite (pure Go SQLite implementation, no CGO).

### Alternatives considered
- **Bun + Drizzle:** 94MB binary, 80ms startup — failed binary size budget
- **Go + mattn/go-sqlite3:** requires CGO toolchain for cross-compile
- **Node.js + SEA:** 40MB binary, slower startup

### Consequences
+ 2.5MB binary, 5ms startup
+ Pure Go — compiles anywhere without C toolchain
+ Full SQL support (WAL mode, indexes, Foreign Keys)
```

---

## Level 4 — PROGRESS.md (see SKILL_PROGRESS_TRACKING.md)

---

## Level 5 — ERROR_LOG.md (see SKILL_ERROR_TRACKING.md)

---

## Level 6 — CHANGELOG.md

Follows [Keep a Changelog](https://keepachangelog.com) format.
