# SKILL: Scalability & Future-Proofing
**ID:** SKILL_SCALABILITY | **Version:** 1.0.0

> Governs how every design decision accounts for future scale —
> in data volume, feature scope, and deployment environment.

---

## The three futures test

Every non-trivial design decision is evaluated against three scenarios before implementation is chosen:

| Future | Question |
|---|---|
| **10x data** | Does this still work with 10,000 questions, 100,000 sessions? |
| **Multi-exam** | Does this still work if we add CCNP, CCST, or CompTIA Network+? |
| **Multi-user** | Does this still work with profile support or shared deployment? |

If a design fails any future test, either:
- Choose a design that passes, or
- Record the known limitation as an ADR with a clear migration path

---

## Database rules

### Index everything used in WHERE/ORDER BY
```typescript
export const questions = sqliteTable('questions', {
  id: text('id').primaryKey(),
  domain: text('domain').notNull(),
  status: text('status').notNull(),
  difficulty: text('difficulty').notNull(),
  timesUsed: integer('times_used').notNull().default(0),
}, (table) => ({
  domainIdx: index('q_domain_idx').on(table.domain, table.status),
  difficultyIdx: index('q_difficulty_idx').on(table.difficulty, table.status),
  usageIdx: index('q_usage_idx').on(table.timesUsed),
}))
```

### Schema migrations, never manual edits
```bash
bun run db:generate
bun run db:migrate
```
Never edit the database directly. Every schema change is a migration file.

### Batch writes for performance
```typescript
// Correct — single transaction
const stmt = db.prepare('INSERT INTO session_answers VALUES (?, ?, ?, ?)')
const tx = db.transaction(() => {
  for (const answer of answers) stmt.run(...answer)
})
tx()

// Wrong — N transactions
for (const answer of answers) {
  db.prepare('INSERT INTO session_answers VALUES (?, ?, ?, ?)').run(...answer)
}
```

---

## Performance budgets

These are hard limits. If an implementation exceeds them, it is redesigned before merging.

| Metric | Budget |
|---|---|
| Cold start (first keypress) | < 50ms |
| Question load (10k questions) | < 100ms |
| Session init (first question drawn) | < 200ms |
| Per-question render | < 5ms |
| DB query (indexed lookup) | < 2ms |
| Session end (save + score) | < 50ms |
| Binary size (compiled) | < 5MB |
| Peak memory usage | < 30MB |

---

## Dependency selection criteria

Before adding any new dependency, answer all five:

1. **Is it maintained?** — last commit within 6 months, issues being responded to
2. **TypeScript-first?** — types bundled, not from `@types/`
3. **Bundle impact?** — what does it add to the compiled binary?
4. **Can we replace it?** — if this package disappears, how hard is the swap?
5. **Does something we already have do this?** — check existing deps first

If any answer is "no" or "bad," either find a better package or build it ourselves.

---

## Refactoring triggers

The AI flags a refactoring task when:

- A file exceeds 300 lines → split by concern
- A function is called from 5+ places with slightly different parameters → generalize
- The same pattern appears 3+ times across files → extract to shared utility
- A query appears without an index → fix immediately
- A hardcoded value appears in production code → move to env

These are not optional backlog items. They are immediate tasks added to PROGRESS.md.

---

## Example: applying the three futures test to dedup

**Decision:** SHA-256 fingerprinting for question dedup

| Future | Pass? | Why |
|---|---|---|
| **10,000 questions** | ✓ | O(n) hash at import, O(1) uniqueness check via index. Import 10k questions in ~1 second. |
| **CCNP + CCST added** | ✓ | Fingerprint is deterministic across exam families. Same question in different exams = same hash = deduped. |
| **Community contributions** | ✓ | Contributors submit JSON; fingerprint prevents them from submitting existing questions. Source field tracks provenance. |
