# SKILL: Documentation Standards
**ID:** SKILL_DOCUMENTATION | **Version:** 1.0.0

> Governs all documentation: code-level (JSDoc), package READMEs,
> architectural records, changelogs, and error logs.
> Applied during Step 6 of every Build Unit.

---

## Documentation hierarchy

```
Level 1 — Code (JSDoc)          ← lives in source files
Level 2 — Package (README.md)   ← lives at project root
Level 3 — Architecture (ADR)    ← lives in docs/ARCHITECTURE.md
Level 4 — Progress (PROGRESS)   ← lives in docs/PROGRESS.md
Level 5 — Errors (ERROR_LOG)    ← lives in docs/ERROR_LOG.md
Level 6 — Changelog (CHANGELOG) ← lives at project root
```

---

## Level 1 — JSDoc standards

### Required on every exported function
```typescript
/**
 * Runs a practice quiz session for the specified domains.
 *
 * Questions are drawn from the database, shuffled using Fisher-Yates,
 * and weighted by exam domain percentage if multiple domains selected.
 *
 * @param options - Quiz configuration (domains, count, difficulty)
 * @param options.domains - Exam domains to include (default: all)
 * @param options.count - Number of questions (default: 20)
 * @param options.difficulty - Difficulty filter (easy, medium, hard)
 *
 * @returns Session results with score and per-domain breakdown
 *
 * @throws {NoQuestionsError} If no published questions match the filters
 * @throws {DatabaseError} If the database connection fails
 *
 * @example
 * const result = await runQuiz({ domains: ['Network Fundamentals'], count: 10 })
 * console.log(result.score) // 80
 */
export async function runQuiz(options: QuizOptions): Promise<QuizResult>
```

### Required on every exported class
```typescript
/**
 * Manages a quiz session lifecycle.
 *
 * Handles question ordering, answer recording, timing, and score calculation.
 * Supports pause/resume via serialization of internal state.
 *
 * @example
 * const session = new QuizSession({ mode: 'practice', domains: ['IP Connectivity'] })
 * await session.start()
 * const next = await session.nextQuestion()
 * await session.recordAnswer(questionId, [0])
 * const result = await session.finish()
 */
export class QuizSession { ... }
```

### Not required (don't over-document)
- Private functions (use clear naming instead)
- Test files (test names are the documentation)
- Self-explanatory type aliases: `type QuestionId = string`

---

## Level 2 — README standards

The project root `README.md` documents the CLI tool:

```markdown
# cisco-quiz

Premium CLI quiz game for Cisco certification exam prep.

## Installation

```bash
# Download the binary (macOS/Linux/Windows)
curl -L https://github.com/.../cisco-quiz -o /usr/local/bin/cisco-quiz
chmod +x /usr/local/bin/cisco-quiz

# Or run from source
bun run src/index.ts
```

## Usage

```bash
# Start a practice quiz
cisco-quiz quiz

# Full exam simulation
cisco-quiz exam

# View progress
cisco-quiz progress

# Review missed questions
cisco-quiz review
```

## Configuration

| Env Variable | Default | Description |
|---|---|---|
| `DB_PATH` | `~/.cisco-quiz/cisco-quiz.db` | Database file location |
| `EXAM_VERSION` | `v1.1` | Blueprint version to use |
| `THEME` | `auto` | Color theme (dark, light, auto) |
| `PASS_THRESHOLD` | `825` | Score needed to pass exam simulation |
```

## Changelog

See [CHANGELOG.md](../../CHANGELOG.md) for release history.
```

---

## Level 3 — Architecture Decision Records (ADR)

Every significant technical decision is recorded in `docs/ARCHITECTURE.md`.

A decision is "significant" if:
- It affects the database schema
- It introduces a new dependency
- It changes how questions are stored or retrieved
- It could reasonably have been made differently
- A future developer might wonder *why* it was done this way

### ADR format
```markdown
## ADR-001: SQLite with Drizzle ORM

**Date:** 2026-06-01
**Status:** Accepted
**Decided by:** Developer + AI (collaborative)

### Context
We need a local database that requires zero configuration from end users
and supports type-safe queries.

### Decision
Use SQLite via Drizzle ORM for type-safe queries with Zod-derived schemas.

### Alternatives considered
- **Raw better-sqlite3:** faster but no type safety, manual migration tracking
- **Prisma:** heavier, slower cold start, not designed for CLI tools
- **JSON file storage:** no querying, no indexing, would need full rewrite at scale

### Consequences
+ Type safety throughout data layer
+ Migration path to PostgreSQL if web companion is added
+ Zero-runtime overhead over raw SQLite
- One extra dependency
```

---

## Level 4 — PROGRESS.md (see SKILL_PROGRESS_TRACKING.md)

---

## Level 5 — ERROR_LOG.md (see SKILL_ERROR_TRACKING.md)

---

## Level 6 — CHANGELOG.md

Follows [Keep a Changelog](https://keepachangelog.com) format.

```markdown
# Changelog

All notable changes to cisco-quiz are documented here.

## [Unreleased]

### Added
- Quiz engine with domain-weighted randomization
- CLI framework with quiz, exam, progress commands

### Fixed
- Nothing yet

## [0.1.0] - 2026-06-20

### Added
- Project scaffold with Bun + TypeScript + Biome + Vitest
- Drizzle ORM schema for questions, sessions, answers
- 700+ seed questions from open-source repos
```
