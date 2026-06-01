# SKILL: Pre-flight Check Protocol
**ID:** SKILL_PREFLIGHT | **Version:** 1.0.0

> Governs the mandatory audit that runs before any Build Unit begins.
> Prevents duplicate code, wasted work, and avoidable regressions.

---

## Rule

**No unit of work begins without a pre-flight check.** This applies to every Build Unit, no matter how small or "obviously new" it seems. The check takes 2 minutes and prevents hours of cleanup.

---

## The five checks

### Check 1 — Existence audit
Search the codebase for any existing implementation of what is about to be built.

```bash
# Search for the function name
grep -r "runQuiz" --include="*.ts" .

# Search for the concept
grep -r "quiz.*engine" --include="*.ts" -i .
grep -r "score.*question" --include="*.ts" -i .

# Check if a module already exports this
grep -r "export.*runQuiz" . --include="*.ts"
```

**Outcome:**
- Nothing found → proceed
- Partial implementation found → decide: extend it or replace it
- Full implementation found → do not duplicate; use or refactor it

### Check 2 — Dependency audit
Check if an existing dependency already provides this functionality.

Questions to answer:
- Does any installed package (commander, clack, drizzle) already do this?
- Would adding a new package be better than building this from scratch?
- If a package is proposed, check: bundle size, maintenance status, TypeScript support, licence

```bash
# Check what's already installed
cat package.json | jq '.dependencies'

# Check what the package exports
bun run -e "import('<package>').then(m => console.log(Object.keys(m)))"
```

### Check 3 — Interface conflict check
Verify the planned interface doesn't conflict with existing types or function signatures.

```bash
# Check shared types for conflicts
grep -r "QuizOptions" src/ --include="*.ts"

# Check if the function name is already exported anywhere
grep -r "export.*runQuiz" . --include="*.ts"
```

### Check 4 — Test conflict check
Ensure the test file doesn't already exist (to avoid overwriting a previous partial test run).

```bash
ls src/__tests__/
```

### Check 5 — Architecture consistency check
Review `docs/ARCHITECTURE.md` for any ADRs that constrain how this unit should be built.

Questions:
- Is there an ADR that dictates the pattern for this type of code?
- Does this unit touch any area marked as "architectural decision pending"?
- Are there open decisions in `SESSION_STATE.json` that must be resolved before this unit?

---

## Pre-flight report format

The AI outputs this before every Build Unit:

```
🔍 PRE-FLIGHT CHECK ── [unit name]
──────────────────────────────────────────────
[1] Existence audit:     CLEAR — no existing implementation found
[2] Dependency audit:    CLEAR — no existing package covers this
[3] Interface conflicts: CLEAR — QuizOptions type confirmed in services
[4] Test file:           CLEAR — no existing test file
[5] Architecture check:  NOTE — ADR-003 requires SHA-256 dedup fingerprinting
                             ✓ Implementation will use crypto.subtle
──────────────────────────────────────────────
Pre-flight passed. Proceeding to DESIGN phase.
```

Or if something is found:

```
🔍 PRE-FLIGHT CHECK ── [unit name]
──────────────────────────────────────────────
[1] Existence audit:     ⚠ PARTIAL MATCH FOUND
    Found: src/services/quiz-engine.ts
    Contains: runQuiz() — similar logic, different interface
    Action required: Decide — extend quiz-engine.ts or replace it?
──────────────────────────────────────────────
Work paused. Awaiting decision on existing implementation.
```

---

## When pre-flight finds an existing implementation

The AI presents the options:

```
⚑ DECISION REQUIRED ── Existing implementation found
──────────────────────────────────────────────
Found: src/services/quiz-engine.ts (runQuiz)

Similarity to planned unit:
  - Same purpose: running a quiz session
  - Different: existing uses sync scoring, planned uses async
  - Existing tests: none
  - Existing callers: none

Option A: Extend quiz-engine.ts
  Refactor the existing function to match the new interface.
  Keeps one implementation, requires reviewing and updating tests.

Option B: Replace quiz-engine.ts
  Mark old as deprecated, implement cleanly.
  Removes the old file after new is proven and adopted.

Option C: Merge
  New file absorbs old file's logic. One commit handles both.

Recommendation: Option C — the existing implementation has no tests
and no callers, so merging is clean with no risk.
──────────────────────────────────────────────
Awaiting your decision.
```
