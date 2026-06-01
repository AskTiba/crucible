# SKILL: Testing Protocol
**ID:** SKILL_TESTING | **Version:** 1.0.0

> Governs all testing standards, patterns, and requirements across the project.
> Applied during Step 5 of every Build Unit.

---

## Testing philosophy

Tests are **specifications, not verifications.** A test written after the code is a confirmation test. Tests written alongside the interface design are specifications that describe the contract the code must honour.

Rule: **write the test structure (describe + it blocks) in Step 3 (DESIGN). Fill in the bodies in Step 5 (TEST).**

---

## Test types and their scope

| Type | Tool | Scope | Required? |
|---|---|---|---|
| Unit | Vitest | Single function/class | Always |
| Integration | Vitest | Module + its real dependencies | For services |
| CLI | Vitest + execa | Full command execution | For every command |

---

## File conventions

```
src/
├── services/
│   └── quiz-engine.ts
└── __tests__/
    └── quiz-engine.test.ts       ← unit tests next to source

src/cli/commands/
├── quiz.ts
└── __tests__/
    └── quiz.test.ts              ← CLI integration tests
```

---

## Unit test structure

```typescript
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { runQuiz } from '../services/quiz-engine'
import type { QuizOptions } from '../types'

describe('runQuiz', () => {
  beforeEach(() => { vi.clearAllMocks() })

  describe('happy path', () => {
    it('returns results with correct count', async () => { ... })
    it('includes per-domain breakdown', async () => { ... })
    it('respects question count limit', async () => { ... })
  })

  describe('edge cases', () => {
    it('handles empty domain selection gracefully', async () => { ... })
    it('handles single question session', async () => { ... })
    it('handles maximum question count', async () => { ... })
  })

  describe('error cases', () => {
    it('throws when no questions found for domain', async () => { ... })
    it('throws when database connection fails', async () => { ... })
  })
})
```

---

## Coverage requirements

```typescript
// vitest.config.ts
coverage: {
  provider: 'v8',
  thresholds: {
    lines: 80,
    functions: 90,
    branches: 75,
    statements: 80,
  },
  exclude: [
    '**/node_modules/**',
    '**/*.d.ts',
    '**/index.ts',
    '**/migrations/**',
  ]
}
```

**Coverage gate is enforced in CI. A PR with coverage below threshold is blocked.**

---

## Mocking rules

- **Mock at the boundary.** Mock external I/O (database, file system). Never mock the unit under test.
- **Use `vi.mock()` for modules,** `vi.fn()` for individual functions.
- **Reset mocks in `beforeEach`** — shared mock state is a source of flaky tests.

```typescript
// Correct: mock the external boundary
vi.mock('../db/index', () => ({
  db: {
    select: vi.fn().mockReturnValue({ from: vi.fn().mockResolvedValue([]) }),
  },
}))

// Wrong: mock the unit under test
vi.mock('../services/quiz-engine', () => ({ runQuiz: vi.fn() }))
```

---

## Test data management

- Use `factories` for complex test objects — never build them inline
- Test data lives in `src/__tests__/fixtures/`
- Use real types from the project — never type test data as `any`

```typescript
// src/__tests__/fixtures/questions.ts
import type { Question } from '../../types'

export const makeQuestion = (overrides?: Partial<Question>): Question => ({
  id: 'test_001',
  text: 'What is the purpose of a default gateway?',
  type: 'single',
  choices: [
    { id: 'a', text: 'To route packets between networks' },
    { id: 'b', text: 'To assign IP addresses' },
    { id: 'c', text: 'To resolve domain names' },
    { id: 'd', text: 'To encrypt traffic' },
  ],
  correctIndices: [0],
  explanation: 'A default gateway routes packets from one network to another.',
  difficulty: 'easy',
  domain: 'Network Fundamentals',
  ...overrides,
})
```

---

## Running tests

```bash
# All tests
bun run test

# Watch mode (during development)
bun run test:watch

# Coverage report
bun run test:coverage

# Specific test file
bun run test -- src/__tests__/services/quiz-engine.test.ts
```

---

## What a failing test tells you

A failing test is **always** one of these situations:

1. **The implementation is wrong** → fix the implementation
2. **The test expectation is wrong** → fix the test (and document why)
3. **The interface contract changed** → go back to DESIGN, update interface, update all consumers
4. **The test depends on a flaky external resource** → mock the boundary properly

**Never delete a failing test. Never `.skip()` a failing test without a linked issue.**
