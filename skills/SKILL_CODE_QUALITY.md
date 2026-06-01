# SKILL: Code Quality Standards
**ID:** SKILL_CODE_QUALITY | **Version:** 1.0.0

> Governs code organization, naming, patterns, and the self-review checklist.
> Applied during Steps 4 and 7 of every Build Unit.

---

## Organization principles

### One concern per file
A file does exactly one thing. Name it after that one thing.

```
✓ quiz-engine.ts          — runs quiz sessions
✓ scoring.ts              — calculates scores
✓ progress.ts             — tracks user progress

✗ utils.ts                — contains "everything else"
✗ helpers.ts              — a grab-bag of unrelated functions
```

### File length limits
- Source files: **300 lines max**
- Test files: **400 lines max** (tests are naturally verbose)
- If a file exceeds the limit, it has more than one concern — split it

### Function length limits
- **40 lines max.** A function longer than 40 lines is doing too many things.
- Extract named helpers — a well-named helper is better than an inline comment.

### Folder structure mirrors domain, not file type
```
✓ src/
    services/quiz-engine.ts       ← grouped by domain (quiz)
    services/scoring.ts
    cli/commands/quiz.ts
    cli/commands/exam.ts

✗ src/
    controllers/                  ← grouped by file type (MVC anti-pattern)
    models/
    helpers/
    utils/
```

---

## Naming conventions

| Category | Convention | Example |
|---|---|---|
| Files | `kebab-case` | `quiz-engine.ts` |
| Directories | `kebab-case` | `cli/commands/` |
| Functions | `camelCase` | `runQuiz()` |
| Variables | `camelCase` | `questionCount` |
| Constants | `SCREAMING_SNAKE_CASE` | `DEFAULT_QUESTION_COUNT` |
| Types/interfaces | `PascalCase` | `QuizOptions` |
| Zod schemas | `camelCase` + `Schema` suffix | `quizSessionSchema` |
| DB columns | `snake_case` | `question_text` |
| Error classes | `PascalCase` + `Error` suffix | `QuestionNotFoundError` |
| Boolean variables | `is/has/can/should` prefix | `isCorrect`, `hasAnswered` |

---

## TypeScript patterns

### Always derive types from Zod schemas
```typescript
import { z } from 'zod'

export const quizSessionSchema = z.object({
  id: z.string().cuid2(),
  mode: z.enum(['practice', 'exam', 'review']),
  score: z.number().min(0).max(100),
  durationSeconds: z.number().int(),
  startedAt: z.date(),
  completedAt: z.date().nullable(),
})

export type QuizSession = z.infer<typeof quizSessionSchema>
```

### Domain-specific error classes
```typescript
export class QuestionNotFoundError extends Error {
  constructor(
    message: string,
    public readonly questionId: string,
    public readonly cause?: unknown,
  ) {
    super(message)
    this.name = 'QuestionNotFoundError'
  }
}
```

### Async/await always — never raw .then()
```typescript
const questions = await loadQuestions(domain)
```

### Guard clauses over nested conditionals
```typescript
async function answerQuestion(questionId: string, selected: number[]): Promise<void> {
  const question = await getQuestion(questionId)
  if (!question) throw new QuestionNotFoundError(questionId)

  const alreadyAnswered = session.has(questionId)
  if (alreadyAnswered) throw new QuestionAlreadyAnsweredError(questionId)

  await recordAnswer(questionId, selected)
}
```

---

## Import organization (enforced by Biome)

```typescript
// 1. Node built-ins
import { randomBytes } from 'node:crypto'

// 2. External packages
import { Command } from 'commander'
import { z } from 'zod'

// 3. Internal modules (relative)
import { db } from '../db/index'
import type { QuizOptions } from '../types'
```

---

## Self-review checklist (Step 7)

```
TYPESCRIPT
[ ] strict mode passes — no type errors (tsc --noEmit)
[ ] no `any` — use unknown + narrowing or generics
[ ] all exported functions have explicit return types
[ ] all types derived from Zod schemas where applicable

STRUCTURE
[ ] each file has exactly one concern
[ ] no file exceeds 300 lines
[ ] no function exceeds 40 lines
[ ] folder structure mirrors domain, not file type

NAMING
[ ] files: kebab-case
[ ] functions: camelCase with intention-revealing names
[ ] booleans: is/has/can/should prefix
[ ] error classes: extend Error, name set in constructor

PATTERNS
[ ] async/await throughout — no raw .then()
[ ] guard clauses over nested conditionals
[ ] domain-specific error classes
[ ] no console.log in production code (use logger)
[ ] no hardcoded config values

QUALITY
[ ] all tests pass
[ ] no commented-out code
[ ] all TODOs have issue references
[ ] JSDoc complete on all exported functions
```
