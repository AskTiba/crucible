# cisco-quiz — Architecture

## Overview

cisco-quiz is a CLI quiz game for Cisco certification exam prep. It serves questions from a SQLite database, tracks user progress across sessions, and supports multiple exam blueprints (v1.1, v2.0, future).

## Tech stack

- **Runtime:** Bun (TypeScript native, fast cold start, single binary compilation)
- **CLI:** Commander (arg parsing) + Clack (interactive prompts)
- **Database:** SQLite via Drizzle ORM (type-safe queries, Zod-derived schemas)
- **Testing:** Vitest (unit + integration)
- **Lint/format:** Biome

## Directory structure

```
cisco-quiz/
├── src/
│   ├── index.ts              ← CLI entry point
│   ├── cli/commands/         ← Command handlers (quiz, exam, progress, review)
│   ├── db/                   ← Drizzle schema, migrations, connection
│   ├── services/             ← Business logic (quiz engine, scoring, progress)
│   ├── questions/            ← JSON question files + seed script
│   └── lib/                  ← Shared utilities (env, logger)
├── docs/                     ← State tracking, progress, ADRs, error log
└── skills/                   ← Development workflow skills
```

## Data flow

```
JSON seed files → drizzle-kit import → SQLite DB
                                           │
                    User runs `cisco-quiz quiz` → cli handler → quiz engine queries DB
                                           │
                    Questions rendered via clack prompts → answers scored → saved to DB
                                           │
                    `cisco-quiz progress` reads session_answers → materialized stats
```

## ADRs

### ADR-001 — SQLite with Drizzle ORM

**Date:** 2026-06-01
**Status:** Accepted

**Context:** Need a local database for questions, sessions, and progress tracking. Must be zero-config for end users.

**Decision:** Use SQLite via Drizzle ORM. Drizzle provides type-safe queries with Zod-derived types, zero-runtime overhead over raw SQLite, and a migration path to PostgreSQL if a web companion is added.

**Consequences:** + Type safety throughout the data layer. + Migrations are version-controlled. - One extra dependency over raw sqlite.

### ADR-002 — Bun compile for distribution

**Date:** 2026-06-01
**Status:** Accepted

**Context:** Need to distribute a single executable with zero runtime dependencies.

**Decision:** `bun build --compile` produces a ~3.4MB standalone binary. Target: bun-linux-x64-modern, bun-darwin-arm64, bun-windows-x64-modern.

**Consequences:** + No Node.js or Bun runtime requirement. + Fast cold start (< 50ms). - Cross-compilation requires CI matrix.

### ADR-003 — SHA-256 fingerprinting for dedup

**Date:** 2026-06-01
**Status:** Accepted

**Context:** Questions imported from multiple open-source sources may overlap.

**Decision:** Each question is fingerprinted (normalized text + sorted choices → SHA-256). Unique constraint in DB. On import, duplicates are skipped with log output.

**Consequences:** + Zero duplicate questions across sources. + Deterministic fingerprinting. - Very slight import time overhead (< 70ms for 700 questions).

### ADR-004 — Lazy command loading

**Date:** 2026-06-01
**Status:** Accepted

**Context:** Cold start time must be < 50ms. Loading all command modules eagerly adds 100ms+.

**Decision:** `commander` actions use dynamic `import()` to load command handlers. Only the requested command's code is loaded.

**Consequences:** + Cold start stays under budget. + Each command can have its own heavy imports without affecting others. - Slightly more complex error handling if dynamic import fails.
