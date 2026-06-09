<div align="center">
  <br/>
  <pre style="font-size: 1.5em; font-weight: bold; color: #a78bfa;">
   ╔══════════════════════════════════════╗
   ║          ⚔  C R U C I B L E  ⚔      ║
   ║    Transformation through challenge  ║
   ╚══════════════════════════════════════╝
  </pre>
  <p>
    <b>A premium CLI quiz engine for Cisco CCNA certification exam prep.</b>
  </p>
  <p>
    <img alt="Go" src="https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white" />
    <img alt="License" src="https://img.shields.io/badge/license-MIT-green" />
    <img alt="Questions" src="https://img.shields.io/badge/questions-2,570-blue" />
    <img alt="Binary Size" src="https://img.shields.io/badge/size-2.5%20MB-purple" />
    <img alt="Platform" src="https://img.shields.io/badge/platform-linux%20%7C%20macOS%20%7C%20Windows-lightgrey" />
  </p>
  <br/>
</div>

---

Crucible is a **terminal-native exam simulator** for CCNA candidates who prefer the keyboard over the browser. It combines a lightweight TUI (Bubbletea), an SQLite-backed session tracker, and a question bank of **2,570 CCNA questions** (1,285 per blueprint version) distributed across **12 domain labels** using real exam blueprint weights.

```bash
# Quick start
make seed   # import the question bank
make quiz   # take a 10-question practice quiz
make exam   # full 102-question timed exam
```

---

## Features

| | Feature | Detail |
|---|---------|--------|
| ⚡ | **Practice Mode** | Interactive quiz with domain picker, weighted randomization |
| ⏱ | **Exam Mode** | Timed simulation (default 120 min, 102 questions), auto-submit on timeout |
| 🎯 | **Blueprint Weighting** | Questions distributed by real CCNA domain percentages |
| 🧩 | **Domain Picker** | Toggle domains on/off — practice specific topics |
| 🧠 | **Session History** | Every answer saved to SQLite with per-domain stats and streaks |
| 🔒 | **No CGO** | Pure Go binary — no platform-specific dependencies |
| 📦 | **Tiny Binary** | 2.5 MB, ~5ms startup |
| 📊 | **Pass/Fail** | 82.5% threshold matching real CCNA |
| 🔄 | **Review Mode** | Retry previously missed questions, track improvement |
| 📈 | **Progress Dashboard** | Per-domain accuracy stats, streaks, weakest-domain highlight |
| 💾 | **Session Resume** | Ctrl+C saves state — resume where you left off |
| 🎚 | **Difficulty Filter** | Practice only easy/medium/hard questions |
| ♻ | **Dedup Import** | SHA-256 fingerprinting prevents duplicate questions |
| 🏷 | **v2.0 Blueprint** | 1,285 questions tagged for both v1.1 and v2.0 blueprints |
| 🧠 | **Spaced Repetition** | SM-2 algorithm schedules reviews based on performance |
| 🏆 | **Achievements** | 8 badges across milestones, streaks, domain coverage |
| 📋 | **Playlists** | Save and load reusable question sets by name |
| 📤 | **CSV Export** | Export session history and per-domain stats to CSV |

---

## Quick Start

```bash
# Build
make build

# Import the 1,285-question bank
make seed

# Take a quiz
make quiz         # 10 questions with domain picker
make play         # 20 questions with domain picker
make subnet       # 10 subnetting-only questions
make exam         # full timed exam simulation
```

Or invoke the binary directly:

```bash
crucible quiz -n 5 -d "Network Fundamentals"
crucible exam -n 50 -t 60
crucible exam -v v2.0
```

---

## Commands

| Command | Description |
|---------|-------------|
| `crucible quiz` | Interactive practice quiz with optional domain picker |
| `crucible exam` | Timed exam simulation (102 Q, 120 min) |
| `crucible seed` | Import questions from JSON source files |
| `crucible backfill-refids` | Assign human-readable IDs to questions |
| `crucible backfill-difficulty` | Assign difficulty tags (easy/medium/hard) via heuristic scoring |
| `crucible backfill-blueprint` | Duplicate v1.1 questions as v2.0 with mapped domains |
| `crucible badges` | View earned achievements and progress toward locked badges |
| `crucible doctor` | Run system health checks |
| `crucible progress` | Progress dashboard with per-domain stats and streaks |
| `crucible export` | Export session history (`sessions`) or per-domain stats (`stats`) as CSV |
| `crucible playlist` | Create, list, show, and delete reusable question playlists |
| `crucible review` | Review previously missed questions |

### `quiz` — Practice Mode

```
Flags:
  -n, --count int          Number of questions (1-200) (default 20)
  -d, --domains string     Comma-separated domains (omit for picker)
  -v, --version string     Blueprint version (v1.1, v2.0) (default "v1.1")
      --difficulty string  Filter by difficulty (easy, medium, hard)
  -p, --profile string     Profile name (default "default")
      --playlist string    Load settings from a saved playlist
```

```bash
crucible quiz -n 10                              # picker screen
crucible quiz -n 5 -d "Subnetting"               # subnetting only
crucible quiz -n 20 -d "IP Connectivity,Network Access"
crucible quiz --difficulty hard                  # hard questions only
crucible quiz --playlist subnet-practice         # from a saved playlist
```

### `exam` — Exam Mode

```
Flags:
  -n, --count int          Number of questions (default 102)
  -t, --time int           Time limit in minutes (default 120)
  -d, --domains string     Comma-separated domains (default: all)
  -v, --version string     Blueprint version (default "v1.1")
      --difficulty string  Filter by difficulty (easy, medium, hard)
      --playlist string    Load settings from a saved playlist
```

```bash
crucible exam                                    # full exam
crucible exam -n 50 -t 60                        # shorter practice exam
crucible exam -v v2.0                            # v2.0 blueprint
crucible exam --playlist subnet-practice         # from a saved playlist
```

### `badges` — Achievements

```bash
crucible badges                               # default profile
crucible badges -p myprofile                  # specific profile
```

Eight milestones unlocked automatically as you study:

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

Badges are checked after every answer — progress persists to the database. Locked badges show a progress bar.

### `playlist` — Reusable Question Sets

```bash
crucible playlist create subnet-practice -d "Subnetting" -n 10 -v v1.1
crucible playlist ls
crucible playlist show subnet-practice
crucible playlist rm subnet-practice
```

Then use with quiz or exam:

```bash
crucible quiz --playlist subnet-practice
crucible exam --playlist subnet-practice
```

The playlist overrides domains, count, difficulty, and blueprint version. Individual flags still work to override specific values on the fly.

### `export` — CSV Data Export

```bash
crucible export sessions > sessions.csv   # all session history
crucible export stats > stats.csv         # per-domain accuracy
crucible export sessions -p myprofile     # specific profile
```

Sessions CSV includes: id, mode, questions, correct, score, duration, timestamps.
Stats CSV includes: domain, attempted, correct, accuracy %, streaks.

### `review` — Review Mode

```
Flags:
  -n, --count int       Number of questions (1-200) (default 20)
      --srs             Review due spaced-repetition cards instead of failed questions
  -p, --profile string  Profile name (default "default")
```

```bash
crucible review                                # review missed questions
crucible review --srs                          # review due SRS cards
crucible review -n 50                          # review 50 missed questions
```

### `doctor` — System Health Check

```bash
crucible doctor
```

Checks database connectivity, schema, question counts, session history, and feature availability.

### `seed` — Import Questions

```
Flags:
  -s, --source string   Path to JSON file or directory (default "questions/sources")
      --force           Re-import duplicate fingerprints
```

```bash
crucible seed
crucible seed -s ./my-questions.json
```

---

## Question Bank

**2,570 questions** (1,285 per blueprint version) across 12 domain labels:

### v1.1

| Domain | Questions | Ref ID |
|--------|----------|--------|
| Network Fundamentals | 483 | `NET-001` → `NET-483` |
| Network Access | 210 | `NAC-001` → `NAC-210` |
| Subnetting | 195 | `SUB-001` → `SUB-195` |
| IP Connectivity | 147 | `IPC-001` → `IPC-147` |
| Security Fundamentals | 123 | `SEC-001` → `SEC-123` |
| IP Services | 68 | `IPS-001` → `IPS-068` |
| Automation and Programmability | 59 | `AUT-001` → `AUT-059` |

### v2.0

| Domain | Questions | Ref ID |
|--------|----------|--------|
| Network Infrastructure and Connectivity | 483 | `NIC-001` → `NIC-483` |
| Switching and Network Access | 210 | `SNA-001` → `SNA-210` |
| IP Routing | 342 | `IPR-001` → `IPR-342` |
| Network Services and Security | 191 | `NSS-001` → `NSS-191` |
| AI, Network Operations and Management | 59 | `AIM-001` → `AIM-059` |

Questions are drawn from open-source CCNA datasets (Z-eq, Hugging Face) plus 24 original gap-fill questions. All deduplicated via SHA-256 fingerprinting.

### Blueprint Weights

| Domain | v1.1 | v2.0 |
|--------|------|------|
| Network Fundamentals | 20% | 25%* |
| Network Access | 20% | 25%* |
| IP Connectivity | 25% | 20%* |
| IP Services | 10% | 20%* |
| Security Fundamentals | 15% | * |
| Automation and Programmability | 10% | 10% |

*After running `crucible backfill-blueprint`, both blueprint versions have their own question pool. Sessions record which version was used via `quiz_sessions.blueprint_ver`.*

---

## Architecture

```
cmd/crucible/          # Entry point (main.go)
├── internal/
│   ├── cli/           # Cobra command definitions
│   ├── db/            # SQLite schema + connection (modernc.org/sqlite)
│   ├── quiz/          # Engine: session lifecycle, weighted selection
│   ├── tui/           # Bubbletea TUI: 4-state model + exam model
│   ├── questions/     # Import pipeline with SHA-256 dedup
│   └── fingerprint/   # Fingerprinting utility
├── questions/sources  # 14 JSON source files (18,649 lines)
└── docs/              # Documentation
```

**Key decisions:**
- **`modernc.org/sqlite`** — Pure Go SQLite, no CGO required. Cross-compiles trivially.
- **SHA-256 fingerprinting** — Deterministic dedup: same question from multiple sources stored once.
- **Largest-remainder allocation** — Exact integer question counts per domain when blueprint weights don't divide evenly.
- **WAL mode** — Better concurrent read performance on SQLite.

---

## TUI Controls

| Screen | Keys |
|--------|------|
| **Domain Picker** | `1-9` toggle · `Enter` start · `q` quit |
| **Question** | `1-9` select · `Enter` confirm · `q` quit |
| **Feedback** | `Enter` continue · `q` quit |
| **Results** | `Enter` / `q` exit |

---

## Database

```
Location:  ~/.crucible/crucible.db
Custom:    $CRUCIBLE_DB_PATH
Engine:    SQLite via modernc.org/sqlite (pure Go, no CGO)
Mode:      WAL, single connection, foreign keys ON
```

```bash
make db-reset          # delete database
```

---

## Development

```bash
make test              # run all tests
make test-ui           # TUI tests only
make build             # stripped binary → dist/crucible
make build-all         # cross-compile (linux + mac + win)
```

Requires Go 1.24+.

---

## Roadmap

| Feature | Status |
|---------|--------|
| Practice quiz with domain picker | ✅ Complete |
| Blueprint-weighted question selection | ✅ Complete |
| Timed exam mode | ✅ Complete |
| Session resume on SIGINT | ✅ Complete |
| Progress dashboard | ✅ Complete |
| Review missed questions | ✅ Complete |
| Difficulty filter | ✅ Complete |
| Difficulty backfill (heuristic) | ✅ Complete |
| v2.0 Blueprint question tagging | ✅ Complete |
| Spaced repetition (SM-2 scheduling) | ✅ Complete |
| Achievements and badges (8 milestones) | ✅ Complete |
| Playlists (saved question sets) | ✅ Complete |
| CSV data export | ✅ Complete |
| Question selection perf (N+1 → single query) | ✅ Complete |

---

<div align="center">
  <small>
    Crucible is an independent study tool and is not affiliated with, endorsed by, or sponsored by Cisco Systems, Inc.
    CCNA is a registered trademark of Cisco Systems, Inc.
  </small>
</div>
