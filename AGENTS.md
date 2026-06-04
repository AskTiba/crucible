# Agent instructions

## Git commit conventions

Follow SKILL_GIT.md and SKILL_BUILD_UNIT.md strictly.
**Never commit `git add -A`** without first running `git status` and `git diff --cached` to verify exactly what's staged.

### Commit rules

1. **One logical change per commit.** If you changed three things, make three commits. Do not mix types.
2. **Never mix concerns.** A single commit must not span: bug fixes + new features + docs + config changes.
3. **Priority order for splits**: `fix` > `feat` > `refactor` > `docs` > `chore`.
   - Example: if you have a bug fix and a docs update, commit the fix first, then the docs.
4. **Stage surgically** with `git add <specific files>`. Never `git add .` or `git add -A` as a blanket action.
5. **Grouping rules:**
   - DO combine: multiple small docs-only changes, multiple test-only changes, or multiple chore/config changes.
   - DO NOT combine: `fix` + `feat`, `feat` + `docs`, or `fix` + `chore` in the same commit.
6. **Amend rules:**
   - Amend only the **most recent unpushed commit** and only if the change fits the same type/scope.
   - Do NOT amend to tack on unrelated changes — make a new commit instead.
   - Never amend pushed commits.

### Pre-commit checklist

```bash
git status                    # see all changes
git diff --cached --stat      # verify exactly what's staged
git diff --cached --name-only # just the file list
# Then: go build ./... && go test ./... -count=1
```

### Amending earlier commits

If you made a multi-concern commit that should have been split (unpushed only):
- Reset with `git reset --mixed HEAD~1`, re-stage by concern, re-commit
- Only do this if you haven't pushed and can reconstruct the changes

## User-friendly commands

```bash
make quiz        # 10 questions with domain picker
make play        # 20 questions with domain picker
make subnet      # 10 subnetting-only questions
make exam        # full exam (100 questions, timed)

make seed        # import/update questions from sources
make progress    # view progress dashboard
make stats       # same as make progress
make smoke-test  # quick verification: build + test + doctor
make test        # run all tests
make test-ui     # TUI tests only (faster)
make test-domain # domain picker tests only
make help        # show all targets
```

## Test commands

```bash
# TUI domain-selection tests
go test ./internal/tui/ -v -count=1

# Just domain picker tests
go test ./internal/tui/ -v -count=1 -run Domain

# All tests
go test ./... -count=1

# Run app (real terminal)
go run ./cmd/crucible/ quiz

# Skip domain picker
go run ./cmd/crucible/ quiz --domains "IP Connectivity,Network Access"

# SRS review (20 due cards)
go run ./cmd/crucible/ review --srs

# Quick smoke test
go run ./cmd/crucible/ quiz -n 5 -d "Network Fundamentals"
```
