# Agent instructions

## User-friendly commands

```bash
make quiz        # 10 questions with domain picker
make play        # 20 questions with domain picker
make subnet      # 10 subnetting-only questions
make exam        # full exam (100 questions, timed)

make seed        # import/update questions from sources
make progress    # view progress dashboard
make stats       # same as make progress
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

# Quick smoke test
go run ./cmd/crucible/ quiz -n 5 -d "Network Fundamentals"
```
