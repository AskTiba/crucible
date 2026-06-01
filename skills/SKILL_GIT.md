# SKILL: Git Workflow Protocol
**ID:** SKILL_GIT | **Version:** 1.0.0

> Governs all branching strategy, commit standards, tagging, and history hygiene.
> Applied during Step 8 of every Build Unit and at every session close.

---

## Branch strategy

```
main                    ← production-ready, always green
└── dev                 ← integration branch, always green
    ├── feat/quiz-engine    ← feature branches (short-lived)
    ├── fix/scoring-bug     ← bug fix branches
    ├── refactor/db-layer
    ├── docs/readme-update
    └── chore/deps-upgrade
```

### Rules
- `main` is never committed to directly — only merged from `dev` via a reviewed PR
- `dev` receives merges only from feature branches with passing tests
- Feature branches are created from `dev`, merged back to `dev`
- Branch names: `type/short-kebab-description` — max 40 chars
- Delete branches immediately after merge — no stale branches

### Creating a branch
```bash
git checkout dev
git pull origin dev
git checkout -b feat/quiz-engine
```

---

## Conventional Commits — strict format

Every commit message follows this format exactly:

```
type(scope): subject (max 72 chars)

[optional body — explain WHY, not WHAT, wrap at 72 chars]

[optional footer]
```

### Types
| Type | When to use |
|---|---|
| `feat` | New functionality added |
| `fix` | Bug fix |
| `refactor` | Code change with no behaviour change |
| `test` | Adding or updating tests |
| `docs` | Documentation only |
| `chore` | Build, deps, config, tooling |
| `perf` | Performance improvement |
| `style` | Formatting (Biome auto-fix) |
| `revert` | Reverting a previous commit |

### Scopes
| Scope | Covers |
|---|---|---|
| `cli` | CLI commands and cobra definitions |
| `db` | Database schema, migrations |
| `questions` | Question data, import pipeline |
| `quiz` | Quiz engine, scoring, session management |
| `exam` | Exam simulation mode |
| `config` | Project config files |
| `deps` | Dependency updates (go.mod) |
| `docs` | Documentation files |
| `session` | Session state files |

### Examples
```bash
# Feature
git commit -m "feat(services): add quiz engine with domain-weighted randomization

Questions are shuffled using Fisher-Yates and weighted by exam domain
percentage. Supports single, multiple, and true/false question types.

Closes #12"

# Fix
git commit -m "fix(cli): prevent double-count on Ctrl+C mid-question"

# Chore
git commit -m "chore(deps): upgrade drizzle-orm to 0.38.0"

# Session state (automated)
git commit -m "chore(session): update state — completed quiz engine unit [2026-06-01]"
```

---

## Commit hygiene rules

- **One logical change per commit.** If you changed three things, make three commits.
- **Never commit failing tests.** Run tests before every commit.
- **Never commit debug code** (`console.log`, `debugger`, `TODO` without issue ref).
- **Never use `git commit -m "wip"` or `"fix"` or `"stuff"`.**
- **Never force-push to `dev` or `main`.**
- **Amend only unpushed commits.**

---

## Pre-commit checklist (runs automatically via Biome + custom hook)

```bash
golangci-lint run ./...  # lint + staticcheck
go vet ./...             # additional static analysis
go test ./...            # all tests pass
go build ./...           # compiles cleanly
```

---

## Tagging and releases

```bash
git tag -a v0.1.0 -m "Phase 2 complete: quiz engine + CLI"
git push origin v0.1.0
```

Versioning follows **Semantic Versioning (semver):**
- `MAJOR`: breaking CLI interface change
- `MINOR`: new feature, backward compatible
- `PATCH`: bug fix, backward compatible

---

## Merge strategy

```bash
git checkout dev
git merge --no-ff feat/quiz-engine -m "feat(services): merge quiz engine feature"
git push origin dev
git branch -d feat/quiz-engine
```

---

## Viewing history

```bash
git log --oneline --graph --decorate
git show <hash>
git bisect start
git bisect bad HEAD
git bisect good <last-known-good-hash>
```
