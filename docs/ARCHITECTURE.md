# cisco-quiz — Architecture

## Overview

cisco-quiz is a CLI quiz game for Cisco certification exam prep. It serves questions from a SQLite database, tracks user progress across sessions, and supports multiple exam blueprints (v1.1, v2.0, future).

## Tech stack

- **Runtime:** Go 1.23 — single ~2.5MB binary, ~5ms cold start
- **CLI (arg parsing):** Cobra (lazy-loaded commands)
- **TUI (interactive):** bubbletea (charmbracelet)
- **Database:** SQLite via modernc.org/sqlite (pure Go, no CGO)
- **Testing:** `go test` (standard library)
- **Lint:** golangci-lint
- **Question dedup:** SHA-256 fingerprinting (normalized text + sorted choices)

## Directory structure

```
cisco-quiz/
├── cmd/cisco-quiz/
│   └── main.go                 ← CLI entry point
├── internal/
│   ├── cli/                    ← Cobra command definitions
│   │   ├── root.go
│   │   ├── quiz_cmd.go
│   │   ├── exam_cmd.go
│   │   ├── progress_cmd.go
│   │   ├── review_cmd.go
│   │   └── seed_cmd.go
│   ├── db/                     ← SQLite connection, schema, migrations
│   │   ├── db.go
│   │   └── schema.go
│   ├── fingerprint/            ← SHA-256 dedup utilities
│   │   └── fingerprint.go
│   ├── questions/              ← Question import pipeline, types, mapping
│   │   ├── import.go
│   │   ├── types.go
│   │   └── mapping.go
│   └── quiz/                   ← Quiz engine, session, scoring
│       ├── engine.go
│       ├── session.go
│       └── scoring.go
├── questions/sources/          ← JSON question source files (Z-eq, Hugging Face, original)
├── docs/                       ← State tracking, progress, ADRs, error log
├── skills/                     ← Development workflow skills (Go conventions)
└── Makefile                    ← build, test, lint targets
```

## Data flow

```
JSON seed files (questions/sources/)
  → internal/questions/import.go (fingerprint dedup via SHA-256)
    → SQLite DB (questions, quiz_sessions, session_answers, profile_stats)
      → internal/quiz/engine.go (StartSession, Fisher-Yates shuffle, fetch)
        → bubbletea TUI (render question, collect answer, score)
          → SQLite DB (session_answers, profile_stats updated)
```

## Database schema

4 tables with covering indexes:

- **questions** — fingerprint, exam_family, blueprint_ver, domain, topic_id, question_text, question_type, choices (JSON), correct_indices (JSON), explanation, difficulty, tags (JSON), source, status, times_used, times_correct
- **quiz_sessions** — mode (practice/exam/review/flashcard), blueprint_ver, profile_id, domains_selected (JSON), question_count, correct_count, score, duration, status, resume_state (JSON)
- **session_answers** — session_id, question_id, selected_indices (JSON), is_correct, time_spent
- **profile_stats** — per-domain stats per profile (attempted, correct, streaks, last_practiced)

## Domain mapping (CCNA v1.1 200-301)

| CCNA Domain | Weight | Questions |
|---|---|---|
| Network Fundamentals | 20% | 483 |
| Network Access | 20% | 210 |
| IP Connectivity | 25% | 147 |
| Security Fundamentals | 15% | 123 |
| IP Services | 10% | 68 |
| Automation and Programmability | 10% | 59 |
| **Total** | **100%** | **1090** |

## ADRs

### ADR-001 — SQLite via modernc.org/sqlite

**Date:** 2026-06-01
**Status:** Accepted

**Context:** Need a local database for questions, sessions, and progress tracking. Must be zero-config for end users. No CGO dependency.

**Decision:** Use SQLite via modernc.org/sqlite (pure Go implementation). WAL mode for concurrent read performance.

**Consequences:** + Zero CGO dependency. + Cross-compilation is simple. + Single-file database in `~/.cisco-quiz/cisco-quiz.db`. - Slightly different behavior from C SQLite in edge cases.

### ADR-002 — Go over Bun/TS and Rust

**Date:** 2026-06-02
**Status:** Accepted

**Context:** Bun compiled binary was 94MB (exceeds <5MB budget). Rust would be overkill for I/O-bound quiz app.

**Decision:** Use Go 1.23. Build with `-ldflags="-s -w"` for 2.5MB stripped binary.

**Consequences:** + Small binary (2.5MB). + Fast cold start (~5ms). + Excellent TUI ecosystem (bubbletea). - Less memory-safe than Rust.

### ADR-003 — SHA-256 fingerprinting for dedup

**Date:** 2026-06-01
**Status:** Accepted

**Context:** Questions imported from multiple open-source sources (Z-eq, Hugging Face) may overlap.

**Decision:** Each question is fingerprinted (normalized text → lowercase, collapse spaces + sorted choices → SHA-256). INSERT OR IGNORE with unique constraint in DB.

**Consequences:** + Zero duplicate questions across sources. + Deterministic fingerprinting. - Very slight import time overhead.

### ADR-004 — Lazy command loading via Cobra

**Date:** 2026-06-01
**Status:** Accepted

**Context:** Cold start time must be < 50ms. Loading all command modules eagerly adds overhead.

**Decision:** Cobra commands are defined as package-level vars in separate files. Only the executed command's handler runs.

**Consequences:** + Cold start stays under budget (~5ms). + Each command can have its own heavy imports.

### ADR-005 — blender-style fingerprint package

**Date:** 2026-06-02
**Status:** Accepted

**Context:** Fingerprint logic needed in both quiz and questions packages. Moving to shared package avoids duplication and circular imports.

**Decision:** Extract `Fingerprint`, `Normalise`, `JoinSorted` into `internal/fingerprint/`.

**Consequences:** + No circular dependency risk. + Single source of truth for dedup logic.
