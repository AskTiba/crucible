# Agent instructions

## Test commands

```bash
# TUI domain-selection tests
go test ./internal/tui/ -v -count=1

# Just domain picker tests
go test ./internal/tui/ -v -count=1 -run Domain

# All tests
go test ./... -count=1

# Run app (real terminal)
go run ./cmd/cisco-quiz/ quiz

# Skip domain picker
go run ./cmd/cisco-quiz/ quiz --domains "IP Connectivity,Network Access"

# Quick smoke test
go run ./cmd/cisco-quiz/ quiz -n 5 -d "Network Fundamentals"
```
