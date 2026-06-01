# SKILL: Progress Tracking & Session Persistence
**ID:** SKILL_PROGRESS_TRACKING | **Version:** 1.0.0

> Governs how project state persists across sessions, computer shutdowns,
> and context resets. The project is always resumable from an exact position.

---

## The persistence mechanism

State lives in **committed files in the git repository.** When the computer shuts down, git holds the state. When a new session starts, the AI reads these files and resumes exactly.

```
docs/
├── SESSION_STATE.json   ← machine-readable — parsed by AI on startup
├── PROGRESS.md          ← human-readable — readable without an AI
├── ARCHITECTURE.md      ← architectural decisions and context
└── ERROR_LOG.md         ← all errors and resolutions
```

**All four files are committed at the end of every session.** This is non-negotiable.

---

## SESSION_STATE.json — specification

```json
{
  "schemaVersion": "1.0.0",
  "projectName": "cisco-quiz",
  "lastSessionEnd": "2026-06-01T18:32:00Z",
  "lastSessionDuration": "2h 14m",

  "progress": {
    "totalUnits": 19,
    "completedUnits": 2,
    "percentComplete": 11,
    "currentPhase": "Phase 1 — Question Data",
    "currentUnit": null
  },

  "lastCompletedUnit": {
    "id": "U002",
    "name": "Git workflow — init, hooks, branch structure",
    "commitHash": "a3f9e2c",
    "completedAt": "2026-06-01T18:30:00Z"
  },

  "currentUnitInProgress": null,

  "nextUnit": {
    "id": "U003",
    "name": "Drizzle schema + DB initialization",
    "description": "Define database tables for questions, sessions, answers, and stats",
    "estimatedComplexity": "medium",
    "dependsOn": ["U001"]
  },

  "completedUnits": [
    { "id": "U001", "name": "Project scaffold — config files", "commitHash": "b1c2d3e" },
    { "id": "U002", "name": "Git workflow — init, hooks, branch structure", "commitHash": "a3f9e2c" }
  ],

  "remainingUnits": [
    { "id": "U003", "name": "Drizzle schema + DB initialization" }
  ],

  "openDecisions": [],

  "openBlockers": [],

  "sessionNotes": "Scaffold complete. Starting question data layer next session."
}
```

---

## PROGRESS.md — specification

Human-readable. Can be understood without any AI or tooling.

```markdown
# cisco-quiz — Build Progress

**Last updated:** 2026-06-01 at 18:32 UTC
**Overall:** 2 of 19 units complete (11%)

---

## Current status

**Phase:** Phase 1 — Question Data
**Current unit:** None in progress
**Next unit:** U003 — Drizzle schema + DB initialization
**Open decisions:** None
**Open blockers:** None

---

## Phase overview

| Phase | Units | Done | Status |
|---|---|---|---|
| Phase 0 — Scaffold | 2 | 2 | ✅ Complete |
| Phase 1 — Question Data | 3 | 0 | 🔄 In progress |
| Phase 2 — Quiz Engine | 5 | 0 | ⏳ Pending |
| Phase 3 — Exam Simulation | 2 | 0 | ⏳ Pending |
| Phase 4 — Polish | 3 | 0 | ⏳ Pending |
| Phase 5 — v2.0 Migration | 3 | 0 | ⏳ Pending |
| Phase 6 — Future | 1 | 0 | ⏳ Pending |
```

---

## Session start procedure (AI executes this)

```
1. Read SESSION_STATE.json → parse all fields
2. Read PROGRESS.md → confirm consistency with state JSON
3. Read ARCHITECTURE.md → load architectural context
4. Read ERROR_LOG.md → note any open errors
5. Output SESSION START REPORT
6. Confirm: "Ready to begin U003 — Drizzle schema. Proceed?"
```

---

## Session close procedure (AI executes this)

```
1. Update SESSION_STATE.json
2. Update PROGRESS.md
3. Commit state files
4. Output SESSION CLOSE REPORT
```

---

## Mid-session interruption handling

If a session ends mid-unit, `currentUnitInProgress` will be set. The AI:
1. Reports the interrupted unit
2. Runs the pre-flight check on it
3. Proposes to either continue from the last checkpoint or restart the unit cleanly
4. Awaits confirmation before proceeding
