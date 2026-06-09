# crucible — Usage Guide

**crucible** is a CLI-based interactive quiz tool for Cisco CCNA certification exam prep. It features a TUI (terminal UI) built with Bubbletea, domain-weighted question selection matching the real CCNA blueprint, and an SQLite-backed session history.

*Transformation through challenge.*

---

## Table of Contents

- [Installation & Setup](#installation--setup)
- [Command Reference](#command-reference)
  - [`quiz` — Interactive Practice](#quiz--interactive-practice)
  - [`exam` — Timed Exam Simulation](#exam--timed-exam-simulation)
  - [`seed` — Import Questions](#seed--import-questions)
  - [`backfill-refids` — Assign Reference IDs](#backfill-refids--assign-reference-ids)
  - [`backfill-difficulty` — Assign Difficulty Tags](#backfill-difficulty--assign-difficulty-tags)
  - [`backfill-blueprint` — Create v2.0 Questions](#backfill-blueprint--create-v20-questions)
  - [`progress` — Progress Dashboard](#progress--progress-dashboard)
  - [`review` — Review Missed Questions](#review--review-missed-questions)
  - [`badges` — Achievements](#badges--achievements)
  - [`playlist` — Saved Question Sets](#playlist--saved-question-sets)
  - [`export` — CSV Data Export](#export--csv-data-export)
  - [`doctor` — System Health Check](#doctor--system-health-check)
- [Makefile Quick Reference](#makefile-quick-reference)
- [TUI Controls](#tui-controls)
- [Scoring & Passing Thresholds](#scoring--passing-thresholds)
- [Domain-Weighted Question Selection](#domain-weighted-question-selection)
- [Question Domains & Counts](#question-domains--counts)
- [Blueprint Weights](#blueprint-weights)
- [Question Import Format](#question-import-format)
- [Database](#database)
- [Environment Variables](#environment-variables)

---

## Installation & Setup

### Build from source

```bash
git clone <repo-url> && cd crucible
make build
```

The binary is placed at `dist/crucible`.

### Seed the database

Before your first quiz, import the question bank:

```bash
make seed
```

Or manually:

```bash
crucible seed
crucible seed --source questions/sources
```

This reads all `.json` files from `questions/sources/` (or a custom path), deduplicates via SHA-256 fingerprinting, and stores them in `~/.crucible/crucible.db`.

### Verify installation

```bash
./dist/crucible quiz -n 3 -d "Network Fundamentals"
```

---

## Command Reference

---

### `quiz` — Interactive Practice

Start an interactive practice quiz with domain selection.

```bash
crucible quiz [flags]
```

#### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--domains` | `-d` | `""` | Comma-separated list of domains (no spaces). Omit to show the domain picker. |
| `--count` | `-n` | `20` | Number of questions (1–200). |
| `--version` | `-v` | `v1.1` | Blueprint version (`v1.1` or `v2.0`). |
| `--difficulty` | | `""` | Filter by difficulty (`easy`, `medium`, `hard`). |
| `--profile` | `-p` | `default` | Profile name for session tracking and resume. |
| `--playlist` | | `""` | Load settings (domains, count, difficulty, version) from a saved playlist. |

#### Examples

```bash
# 10 questions with domain picker (interactive)
crucible quiz -n 10

# 5 questions from specific domains (skips picker)
crucible quiz -n 5 -d "Network Fundamentals,IP Connectivity"

# 20 questions from a single domain
crucible quiz -n 20 -d "Subnetting"

# All domains, v2.0 blueprint, 8 questions
crucible quiz -n 8 -v v2.0

# 10 hard-difficulty questions from IP Connectivity
crucible quiz -n 10 -d "IP Connectivity" --difficulty hard

# Load from a saved playlist
crucible quiz --playlist subnet-practice
```

#### Flow

1. **If `--domains` is omitted**: Shows the domain selection screen. Press `1–9` to toggle domains, `Enter` to start.
2. **Question screen**: Select answers with `1–9`, confirm with `Enter`.
3. **Feedback screen**: Shows correct/incorrect with explanation. `Enter` to continue.
4. **Results screen**: Score, pass/fail (82.5% threshold), per-domain breakdown. Any key to exit.

---

### `exam` — Timed Exam Simulation

Start a timed exam simulation mirroring the real CCNA exam format.

```bash
crucible exam [flags]
```

#### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--domains` | `-d` | `""` | Comma-separated domains (default: all domains). |
| `--count` | `-n` | `102` | Number of questions (1–200). Matches real CCNA. |
| `--version` | `-v` | `v1.1` | Blueprint version (`v1.1` or `v2.0`). |
| `--time` | `-t` | `120` | Time limit in minutes. |
| `--difficulty` | | `""` | Filter by difficulty (`easy`, `medium`, `hard`). |
| `--playlist` | | `""` | Load settings (domains, count, difficulty, version) from a saved playlist. |

#### Examples

```bash
# Full exam simulation (102 questions, 120 min)
crucible exam

# Shorter practice exam (50 questions, 60 min)
crucible exam -n 50 -t 60

# Custom domains exam
crucible exam -d "IP Connectivity,Network Access" -n 30 -t 45

# v2.0 blueprint
crucible exam -v v2.0 -n 100 -t 120

# Load from a saved playlist
crucible exam --playlist subnet-practice
```

#### Flow

1. **No domain picker** — all domains are selected automatically with blueprint-weighted distribution (or use `--domains` to restrict).
2. **Question screen** — includes a countdown timer (`⏱  1h 42m 15s remaining`) at the top. Timer turns red when under 5 minutes.
3. **Feedback screen** — timer remains visible.
4. **Time runs out** — the exam auto-submits and jumps to results with "⚠ TIME'S UP".
5. **Results screen** — shows "✓ PASSED" / "✗ FAILED" at 82.5% threshold, duration (used / total), per-domain breakdown.

#### Key differences from quiz mode

| Aspect | `quiz` | `exam` |
|--------|--------|--------|
| Domain picker | Yes (unless `-d` set) | No (all domains) |
| Timer | None | Countdown (default 120 min) |
| Default questions | 20 | 102 |
| Auto-submit on timeout | N/A | Yes |
| Mode saved to DB | `practice` | `exam` |

---

### `seed` — Import Questions

Import questions from JSON source files into the SQLite database. Uses SHA-256 fingerprinting to prevent duplicate questions.

```bash
crucible seed [flags]
```

#### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--source` | `-s` | `questions/sources` | Path to a JSON file or directory containing `.json` files. |
| `--force` | | `false` | Re-import even if duplicate fingerprints exist. |

#### Examples

```bash
# Import all questions from default sources directory
crucible seed

# Import from a specific file
crucible seed -s ./my-questions.json

# Import from a custom directory
crucible seed -s /path/to/questions

# Force re-import duplicates
crucible seed --force
```

#### Output

```
Import complete:
  Total:   58
  New:     58
  Skipped: 0
  Errors:  0
```

- **New**: Questions that were inserted (new fingerprints).
- **Skipped**: Duplicates (fingerprint already exists). These are NOT re-imported unless `--force` is used.
- **Errors**: Questions that failed to parse or insert.

The import runs in a single SQLite transaction for performance.

---

### `backfill-refids` — Assign Reference IDs

Assign `ref_id` values (e.g. `NET-001`, `SUB-042`) to any questions that are missing them. This is an idempotent one-off command.

```bash
crucible backfill-refids
```

There are no flags. The command:
1. Finds all questions where `ref_id IS NULL`.
2. Groups them by domain.
3. Determines the existing max ref_id number per domain.
4. Assigns sequential IDs (`DOM-XXX`) in order of `created_at`.

```bash
$ crucible backfill-refids
Backfilled 0 questions with ref_ids
```

---

### `backfill-difficulty` — Assign Difficulty Tags

Analyse question properties and assign difficulty tags (easy/medium/hard) using a heuristic scoring model. Factors in: question type, choice count, correct answer count, text length, explanation length, and domain.

```bash
crucible backfill-difficulty
```

#### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--from-stats` | `false` | Override heuristic with actual performance stats (requires ≥5 attempts per question). |

#### What it does

1. **Heuristic pass**: scores every published question (0–100) using question type, choice count, correct answer count, text length, explanation length, and domain.
2. **Distribution**: splits scores into three equal buckets — bottom third → `easy`, middle → `medium`, top third → `hard`.
3. **Performance override** (with `--from-stats`): questions attempted 5+ times get their difficulty adjusted by actual correct rate — ≥80% → `easy`, ≤50% → `hard`, otherwise → `medium`.
4. Updates only questions whose difficulty changed.
5. Prints a summary: `easy: X   medium: Y   hard: Z`.

```bash
$ crucible backfill-difficulty
Tagged 798 questions with difficulty:
  easy:   238
  medium: 0
  hard:   560
```

Idempotent — safe to re-run after importing new questions.

---

### `backfill-blueprint` — Create v2.0 Questions

Duplicate all published v1.1 questions as v2.0 entries with mapped domains. This makes the `--version v2.0` flag actually return questions instead of zero results.

```bash
crucible backfill-blueprint
```

#### Domain Mapping

| v1.1 Domain | v2.0 Domain |
|-------------|-------------|
| Network Fundamentals | Network Infrastructure and Connectivity |
| Network Access | Switching and Network Access |
| IP Connectivity | IP Routing |
| Security Fundamentals | Network Services and Security |
| IP Services | Network Services and Security |
| Automation and Programmability | AI, Network Operations and Management |
| Subnetting | IP Routing |

#### How it works

1. Queries all published v1.1 questions.
2. Maps each to a v2.0 domain.
3. Inserts a new row with `blueprint_ver = 'v2.0'`, new UUID, modified fingerprint, and mapped domain.
4. Skips questions that already have a v2.0 counterpart (idempotent).

After running, `crucible quiz -v v2.0` and `crucible exam -v v2.0` will draw from the v2.0 question pool with v2.0 domain weights.

```bash
$ crucible backfill-blueprint
v2.0 blueprint backfill complete:
  created: 1285
  skipped: 0
```

Idempotent — safe to re-run.

---

### `progress` — Progress Dashboard

View your study history, per-domain accuracy, streaks, and weak-spot analysis.

```bash
crucible progress [flags]
```

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--profile` | `-p` | `default` | Profile name. |

#### Display

1. **Overall** — total sessions, questions answered, average score (%), total time spent.
2. **By Domain** — per-domain correct/attempted with percentage. The weakest domain (lowest accuracy) is marked with `←` and rendered in red.
3. **Streaks** — current and best correct-answer streaks per domain.

```bash
crucible progress
crucible progress --profile custom
```

---



### `review` — Review Missed Questions

Review questions you answered incorrectly in previous sessions, or due spaced-repetition cards. Shows deduplicated failures ordered by most recent first.

```bash
crucible review [flags]
```

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--domains` | `-d` | `""` | Comma-separated list of domains. |
| `--profile` | `-p` | `default` | Profile name. |
| `--difficulty` | | `""` | Filter by difficulty (`easy`, `medium`, `hard`). |
| `--srs` | | `false` | Spaced-repetition mode (show due cards instead of all failures). |
| `--count` | `-n` | `20` | Number of cards to review (only with `--srs`). |

#### Flow (plain review)

1. **ALL CLEAR** — if no failed questions are found, shows a green `✓ ALL CLEAR` screen.
2. **Question screen** — each question is labelled "Previously failed". Select and confirm as normal.
3. **Feedback screen** — shows "✓ RETRY CORRECT" or "✗ STILL INCORRECT".
4. **Results screen** — shows retry score. If all retries were correct: `✓ ALL CAUGHT UP`.

#### Flow (SRS review with `--srs`)

1. **Fetch due cards** — questions where `next_review ≤ now` are selected, ordered by oldest review date first.
2. **Question screen** — same TUI, labelled "Due for review".
3. **Answer triggers SM-2** — correct = grade 4 (interval grows, EF unchanged); incorrect = grade 0 (interval reset to 1 day, EF decreases by 0.8).
4. **Results screen** — shows "Cards reviewed" and "Next review: scheduled by SM-2 algorithm".

#### Examples

```bash
# Standard review of past failures
crucible review

# Review specific domains
crucible review --domains "Subnetting"
crucible review --difficulty hard

# Spaced-repetition review (20 cards due soonest)
crucible review --srs

# SRS with 50 cards from a specific domain
crucible review --srs -n 50 -d "IP Routing"
```

---

### `badges` — Achievements

View your earned achievements and progress toward locked badges. Eight milestones tracked automatically.

```bash
crucible badges [flags]
```

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--profile` | `-p` | `default` | Profile name. |

#### Badges

| Badge | Requirement |
|-------|-------------|
| 🎯 **First Session** | Complete your first quiz session |
| 💯 **Centurion** | Answer 100 questions total |
| 🔥 **Hot Streak** | Get 10 correct in a row |
| 🎪 **Jack of All Trades** | Practice all 12 domains |
| 🏃 **Marathon** | Complete 10 sessions |
| ✨ **Perfectionist** | Score 100% on a session (min 10 questions) |
| 📚 **Scholar** | Study for 5 hours total |
| ⚔️ **Iron Will** | Complete a full 100-question exam |

```bash
crucible badges                     # default profile
crucible badges -p myprofile        # specific profile
```

Progress is checked after every answer. Locked badges show a progress bar.

---

### `playlist` — Saved Question Sets

Create, list, and manage reusable question playlists for quick access to your preferred study sessions.

```bash
crucible playlist create <name> [flags]
crucible playlist ls
crucible playlist show <name>
crucible playlist rm <name>
```

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--domains` | `-d` | `""` | Comma-separated list of domains. |
| `--count` | `-n` | `20` | Number of questions (1–200). |
| `--difficulty` | | `""` | Difficulty filter (`easy`, `medium`, `hard`). |
| `--version` | `-v` | `v1.1` | Blueprint version (`v1.1` or `v2.0`). |
| `--profile` | `-p` | `default` | Profile name. |

```bash
# Create a subnetting practice playlist
crucible playlist create subnet-practice -d "Subnetting" -n 10

# List saved playlists
crucible playlist ls

# Show playlist details
crucible playlist show subnet-practice

# Delete a playlist
crucible playlist rm subnet-practice

# Use with quiz or exam
crucible quiz --playlist subnet-practice
crucible exam --playlist subnet-practice
```

Playlists override domains, count, difficulty, and blueprint version. Individual CLI flags override playlist values.

---

### `export` — CSV Data Export

Export session history or per-domain stats as CSV to stdout. Pipe to a file to save.

```bash
crucible export sessions [flags]
crucible export stats [flags]
```

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--profile` | `-p` | `default` | Profile name. |

```bash
# Export all session history
crucible export sessions > sessions.csv

# Export per-domain stats
crucible export stats > stats.csv

# Specific profile
crucible export sessions -p myprofile > my-sessions.csv
```

Sessions CSV columns: `id, mode, profile, questions, correct, score, duration_secs, started_at, completed_at, status`.
Stats CSV columns: `profile, domain, attempted, correct, accuracy_pct, current_streak, best_streak, last_practiced`.

---

### `doctor` — System Health Check

Run diagnostic checks on your crucible installation: database connectivity, schema, question counts, session history, and feature availability.

```bash
crucible doctor
```

No flags. Outputs a formatted report showing pass/fail for each check.

---

## Makefile Quick Reference

| Command | What it runs |
|---------|-------------|
| `make quiz` | `crucible quiz -n 10` (10 questions, domain picker) |
| `make play` | `crucible quiz -n 20` (20 questions, domain picker) |
| `make subnet` | `crucible quiz -n 10 -d "Subnetting"` (10 subnetting questions) |
| `make exam` | `crucible exam -n 102 --time 120` (102 questions, 120 min) |
| `make seed` | `crucible seed` (import all questions) |
| `make build` | Build stripped binary to `dist/crucible` |
| `make test` | Run all tests |
| `make test-ui` | Run TUI tests only (faster) |
| `make test-domain` | Run domain picker tests only |
| `make db-reset` | Delete `~/.crucible/crucible.db` |
| `make clean` | Remove `dist/` directory |
| `make help` | Show all targets |

---

## TUI Controls

### Domain Selection Screen (`quiz` mode only)

| Key | Action |
|-----|--------|
| `1`–`9` | Toggle domain on/off |
| `Enter` | Start quiz with selected domains |
| `q` / `Ctrl+C` | Quit |

### Question Screen (`quiz` and `exam`)

| Key | Action |
|-----|--------|
| `1`–`9` | Toggle answer selection |
| `Enter` / `Space` | Confirm answers and submit |
| `q` / `Ctrl+C` | Quit |

### Feedback Screen

| Key | Action |
|-----|--------|
| `Enter` / `Space` | Continue to next question |
| `q` / `Ctrl+C` | Quit |

### Results Screen

| Key | Action |
|-----|--------|
| `Enter` / `Space` / `q` | Exit |

---

## Scoring & Passing Thresholds

- **Passing threshold**: 82.5% (825/1000 — matches CCNA exam).
- Displayed as PASSED (green) or FAILED (red) in results.
- In exam mode, duration is shown as `used / total` (e.g. `45m 12s / 2h 0m 0s`).

---

## Domain-Weighted Question Selection

Questions are distributed across domains according to the CCNA blueprint weights, not drawn uniformly.

### How it works

1. The engine reads the blueprint weight map for the selected version (`v1.1` or `v2.0`).
2. If the user selects only a subset of domains, the weights are **re-normalised** proportionally.
3. A **largest-remainder method** allocates exact integer question counts per domain.
4. All eligible IDs are fetched in a single query, shuffled in Go using Fisher-Yates, then partitioned per domain.

### Why largest-remainder?

Ensures exact question counts per domain. Example: 20 questions across 6 domains doesn't divide evenly — largest remainder distributes the remainders to the domains with the highest fractional parts.

### Fallback for custom domains

If a domain (like `Subnetting`) has no blueprint weight, questions are distributed equally across all selected domains.

---

## Question Domains & Counts

### v1.1

| Domain | Count | Ref ID Prefix |
|--------|-------|---------------|
| Network Fundamentals | 483 | `NET-XXX` |
| Network Access | 210 | `NAC-XXX` |
| IP Connectivity | 147 | `IPC-XXX` |
| Security Fundamentals | 123 | `SEC-XXX` |
| IP Services | 68 | `IPS-XXX` |
| Automation and Programmability | 59 | `AUT-XXX` |
| Subnetting | 195 | `SUB-XXX` |
| **Total (v1.1)** | **1,285** | |

### v2.0

| Domain | Count | Ref ID Prefix |
|--------|-------|---------------|
| Network Infrastructure and Connectivity | 483 | `NIC-XXX` |
| Switching and Network Access | 210 | `SNA-XXX` |
| IP Routing | 342 | `IPR-XXX` |
| Network Services and Security | 191 | `NSS-XXX` |
| AI, Network Operations and Management | 59 | `AIM-XXX` |
| **Total (v2.0)** | **1,285** | |

**Combined total**: 2,570 questions across both blueprint versions.

`ref_id` values are human-readable identifiers like `NET-042`, `SUB-195`.

---

## Blueprint Weights

### CCNA v1.1

| Domain | Weight |
|--------|--------|
| Network Fundamentals | 20% |
| Network Access | 20% |
| IP Connectivity | 25% |
| IP Services | 10% |
| Security Fundamentals | 15% |
| Automation and Programmability | 10% |

### CCNA v2.0

| Domain | Weight |
|--------|--------|
| Network Infrastructure and Connectivity | 25% |
| Switching and Network Access | 25% |
| IP Routing | 20% |
| Network Services and Security | 20% |
| AI, Network Operations and Management | 10% |

---

## Question Import Format

### Source file format

JSON files are arrays of question objects:

```json
[
  {
    "question": "What subnet mask corresponds to a /25 prefix?",
    "options": [
      "255.255.255.0",
      "255.255.255.128",
      "255.255.255.192",
      "255.255.255.224"
    ],
    "correct": 1,
    "category": "Subnetting",
    "explanation": "A /25 prefix has 25 network bits...",
    "difficulty": "easy",
    "questionType": "single"
  }
]
```

### Field reference

| Field | Required | Type | Description |
|-------|----------|------|-------------|
| `question` | yes | `string` | The question text. |
| `options` | yes | `[string]` | Answer choices. At least 1. |
| `correct` | yes | `int`, `[int]`, `string`, or `[string]` | Correct answer(s). See below. |
| `category` | no | `string` | Mapped to a CCNA blueprint domain (see mapping). |
| `explanation` | no | `string` | Explanation shown after answering. |
| `difficulty` | no | `string` | `easy`, `medium`, or `hard`. Default: `medium`. |
| `questionType` | no | `string` | `single` or `multiple`. Auto-detected if `correct` has >1 index. |

### `correct` field formats

The importer accepts `correct` in any of these formats:

```json
// Single index (int)
"correct": 1

// Multiple indices ([int]) — automatically sets questionType to "multiple"
"correct": [0, 2]

// Exact text match (string)
"correct": "255.255.255.128"

// Multiple text matches ([string])
"correct": ["Option A text", "Option C text"]
```

### Category → Domain Mapping

The `category` field is mapped to a CCNA domain. If no mapping exists, it defaults to `Network Fundamentals`.

| Source Category | Mapped Domain |
|----------------|---------------|
| Network Fundamentals | Network Fundamentals |
| IP Addressing IPv4/IPv6 | Network Fundamentals |
| OSI Model | Network Fundamentals |
| Network Access | Network Access |
| Switching & VLAN | Network Access |
| Wireless LANs | Network Access |
| Routing & Protocols | IP Connectivity |
| WAN & SDN/Virtualization | IP Services |
| Security AAA & ACL | Security Fundamentals |
| Automation & DevOps | Automation and Programmability |
| Subnetting | Subnetting |
| (others...) | (see `internal/questions/mapping.go`) |

---

## Database

### Location

```
~/.crucible/crucible.db
```

Custom path via the `CRUCIBLE_DB_PATH` environment variable.

### Engine

SQLite via `modernc.org/sqlite` (pure Go — no CGO, no system SQLite library).

- WAL journal mode
- Single connection (`SetMaxOpenConns(1)`)
- Foreign keys enabled

### Tables

| Table | Purpose |
|-------|---------|
| `questions` | All quiz questions (2,570 rows) |
| `quiz_sessions` | Session records for practice and exam runs |
| `session_answers` | Per-question answer records |
| `profile_stats` | Per-domain accuracy and streaks |
| `achievements` | Earned badge records with progress |
| `saved_lists` | Reusable question playlists |

### Reset

```bash
make db-reset
rm -f ~/.crucible/crucible.db
```

You'll need to re-run `crucible seed` after a reset.

---

## Environment Variables

| Variable | Purpose |
|----------|---------|
| `CRUCIBLE_DB_PATH` | Custom SQLite database path (overrides default `~/.crucible/crucible.db`). |

---

## Tips & Best Practices

- **Quick smoke test**: `crucible quiz -n 5 -d "Network Fundamentals"`
- **Subnetting practice**: `crucible quiz -n 10 -d "Subnetting"` (195 subnetting questions available)
- **Exam simulation**: `crucible exam -n 50 -t 30` for a shorter timed session
- **Multiple domains**: Use quotes: `-d "IP Connectivity,Network Access"`
- **No spaces in domain names**: Domain names in the `-d` flag should match exactly what appears in the picker
- **After import**: Run `crucible backfill-refids` if any questions are missing `ref_id` values
