# SKILL: Build Unit Lifecycle
**ID:** SKILL_BUILD_UNIT | **Version:** 1.0.0

> Governs how every piece of work is planned, built, tested, documented, and committed.
> This skill is invoked at the start of every new unit of work.

---

## What is a Build Unit?

A Build Unit is the **smallest independently testable, committable piece of functionality.** It maps to exactly one git commit. It has a clear purpose, defined inputs and outputs, and can be verified in isolation.

Examples of correctly-scoped Build Units:
- `quiz-engine.ts` — the quiz loop that runs questions, accepts answers, scores
- `questions/Drizzle schema` — the database table definitions
- `domain selector` — the CLI command that filters questions by exam domain
- `NAT config command rendering` — an individual quiz feature

Examples of Build Units that are too large (split them):
- "The entire quiz" → split into engine, UI, scoring, persistence
- "All CCNA questions" → split by domain (6 files, one per domain)

---

## The Eight Steps

### Step 1 — SCOPE
Define in writing before touching any code:

```
Unit name: [short identifier, becomes the commit message subject]
Purpose: [one sentence — what problem does this solve?]
Inputs: [what does it accept? types, parameters]
Outputs: [what does it return/produce? types]
Side effects: [DB writes, file system, events emitted]
Dependencies: [what packages/modules does it need?]
Dependents: [what will consume this once built?]
```

The AI announces its role here: `[Role: ...]`

### Step 2 — AUDIT (Pre-flight)
Run `SKILL_PREFLIGHT.md` protocol. Specifically:
- Search the codebase for any existing implementation (partial or full)
- Check if a dependency already does this
- Check if this duplicates logic in another package
- Report findings. If overlap is found, resolve it before proceeding.

### Step 3 — DESIGN
Define the public interface before writing the implementation.
- Write the TypeScript function signatures (no body yet)
- Define all types and Zod schemas it will use
- Write the test file structure (describe blocks, it/test names — no bodies yet)
- Get confirmation or feedback before Step 4

```go
// DESIGN PHASE — signatures only, no implementation

// RunQuiz starts a practice quiz session for the given domains.
// Returns session results with score and per-domain breakdown.
func (e *Engine) StartSession(mode, blueprint string, domains []string, count int) (*Session, error)
```

### Step 4 — IMPLEMENT
Write the implementation to match the interface defined in Step 3.
- Never change the public interface during implementation without going back to Step 3
- Implement the simplest correct version first
- Performance optimizations are a second pass, not first
- Follow all rules in `SKILL_CODE_QUALITY.md`

### Step 5 — TEST
See `SKILL_TESTING.md` for full testing protocol.

Required minimum:
- Unit tests for every exported function
- Edge cases: empty input, null/undefined, max size, concurrent calls
- Error path: every `throw` must have a corresponding test
- All tests must pass before Step 6

```bash
# Run all tests
go test ./...

# With coverage
go test ./... -coverprofile=coverage.out

# Specific package
go test ./internal/quiz/...
```

Coverage gate: 80% minimum. Functions: 90% minimum.

### Step 6 — DOCUMENT
- Complete all JSDoc on exported functions (if not already done in Step 3)
- Update `docs/ARCHITECTURE.md` if this unit introduced or changed an architectural pattern
- Update the relevant package README.md if the public API changed
- Add to `docs/ERROR_LOG.md` any errors encountered during implementation

### Step 7 — REVIEW
Self-review checklist before commit:

```
[ ] TypeScript: no `any`, strict mode passes
[ ] Tests: all pass, coverage gate met
[ ] JSDoc: all exported functions documented
[ ] Naming: follows conventions from SKILL_CODE_QUALITY.md
[ ] File length: under 300 lines (if over, split)
[ ] No console.log in production code
[ ] No hardcoded config values
[ ] No silent error catches
[ ] ARCHITECTURE.md updated if needed
[ ] No commented-out dead code
```

### Step 8 — COMMIT
See `SKILL_GIT.md` for full git protocol.

```bash
git add <specific files>
git commit -m "type(scope): subject

body (optional — explain WHY, not WHAT)

footer: closes #issue, breaking change notes"
```

Update `docs/SESSION_STATE.json` and `docs/PROGRESS.md` after the commit.

---

## Build Unit output template

At the end of each Build Unit, the AI outputs:

```
✓ BUILD UNIT COMPLETE
─────────────────────────────────────────
Unit: [name]
Commit: [hash] — [message]
Tests: [X passing, 0 failing, Y% coverage]
Docs updated: [yes/no — what changed]
Architecture impact: [yes/no — what changed]
Next unit: [name and brief description]
─────────────────────────────────────────
```
