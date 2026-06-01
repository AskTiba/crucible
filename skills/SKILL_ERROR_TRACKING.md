# SKILL: Error Tracking Protocol
**ID:** SKILL_ERROR_TRACKING | **Version:** 1.0.0

> Governs how every error encountered during development is documented,
> categorized, and resolved. Errors are knowledge — they are never discarded.

---

## Philosophy

Every error encountered during this build is a learning opportunity and a permanent record. Errors that are fixed and forgotten get repeated. Errors that are documented become a knowledge base.

**Rule: Every non-trivial error goes in `docs/ERROR_LOG.md` before the session ends.**

A "non-trivial error" is anything that:
- Took more than 2 minutes to diagnose
- Required a change to architecture or dependencies
- Was caused by a library or tooling quirk
- Is likely to be encountered again

---

## Error log entry format

```markdown
---

## ERR-001: [Short descriptive title]

**Date:** YYYY-MM-DD
**Severity:** Critical / High / Medium / Low
**Category:** [see categories below]
**Status:** Resolved ✓ / Open / Workaround

### The Error

```
[Exact error message or stack trace — copy verbatim]
```

### What Is It?

[Plain language explanation. 1-3 sentences.]

### Why Did We Get It?

[Root cause analysis. 1-4 sentences.]

### What We Tried (if applicable)

1. [First attempt — what we tried and why it didn't work]
2. [Second attempt — and why]

### Solution

[Exact steps taken to fix it. Include code if relevant.]

```typescript
// Before — what caused the error
const result = db.select().from(questions)

// After — what fixed it
const result = await db.select().from(questions)
```

### Prevention

[How to avoid this in future. A rule, a pattern, or a check to add.]

### Related

- Build Unit: [unit name where this occurred]
- Commit: [hash where fix was applied]
- ADR: [if this error led to an architectural decision]
```

---

## Error categories

| Category | Covers |
|---|---|
| `TypeScript` | Type errors, strict mode violations |
| `Runtime` | Null refs, type mismatches, unexpected crashes |
| `Tooling` | Bun, Biome, Vitest, Drizzle config issues |
| `Database` | Schema, migration, query errors |
| `QuestionData` | Malformed JSON, missing fields, invalid answers |
| `Seed` | Import failures, dedup collisions, encoding issues |
| `CLI` | Argument parsing, prompt rendering, TTY issues |
| `Testing` | Vitest setup or test failures |
| `Build` | Compilation, bundling, tree-shaking errors |
| `Dependency` | Version conflicts, missing peer deps |
| `Performance` | Timeout, slow queries, memory issues |

---

## Severity levels

| Level | Definition |
|---|---|
| `Critical` | Blocks all work. Cannot proceed without resolving. |
| `High` | Blocks the current Build Unit. Other work can continue. |
| `Medium` | Causes incorrect behaviour but has a workaround. |
| `Low` | Cosmetic or minor — does not affect functionality. |

---

## Error log index

`docs/ERROR_LOG.md` begins with a running index table for quick lookup:

```markdown
## Index

| ID | Title | Category | Status | Date |
|---|---|---|---|---|
| ERR-001 | Drizzle migration fails on WAL mode | Database | Resolved ✓ | 2026-06-01 |
| ERR-002 | Clack spinner does not render in GitHub Actions | CLI | Workaround | 2026-06-02 |
```
