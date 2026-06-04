BINARY_NAME=crucible
GOARCH=$(shell go env GOARCH)
GOOS=$(shell go env GOOS)

# ── Quick start ──────────────────────────────────────────────────

default: quiz

## Just take a quiz (10 questions, domain picker)
.PHONY: quiz
quiz: build
	./dist/$(BINARY_NAME) quiz -n 10

## Quiz with all domains (20 questions, domain picker)
.PHONY: play
play: build
	./dist/$(BINARY_NAME) quiz -n 20

## Practice only subnetting questions (10 questions)
.PHONY: subnet
subnet: build
	./dist/$(BINARY_NAME) quiz -n 10 -d "Subnetting"

## Exam simulation (100 questions, 120 min timer)
.PHONY: exam
exam: build
	./dist/$(BINARY_NAME) exam -n 102 --time 120

## Re-import all questions from sources
.PHONY: seed
seed: build
	./dist/$(BINARY_NAME) seed --source questions/sources

## Review failed questions
.PHONY: review
review: build
	./dist/$(BINARY_NAME) review

## View stats
.PHONY: stats progress
stats progress: build
	./dist/$(BINARY_NAME) progress

## Quick smoke test — build, test, check health
.PHONY: smoke-test
smoke-test: build
	@echo "=== Crucible Smoke Test ==="
	@go test ./... -count=1 > /dev/null 2>&1 && echo "  ✓ Tests pass" || echo "  ✗ Tests failed"
	@./dist/$(BINARY_NAME) doctor
	@echo "=== Done ==="

## Show this help
.PHONY: help
help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Practice:"
	@echo "  make quiz     10 questions (domain picker)"
	@echo "  make play     20 questions (domain picker)"
	@echo "  make subnet   Just subnetting (10 questions)"
	@echo "  make exam     100 questions, timed exam"
	@echo "  make review   Review previously failed questions"
	@echo ""
	@echo "Stats:"
	@echo "  make stats     View progress dashboard"
	@echo "  make progress  View progress dashboard"
	@echo ""
	@echo "Import:"
	@echo "  make seed     Import all questions from sources"
	@echo ""
	@echo "Dev:"
	@echo "  make test         Run all tests"
	@echo "  make test-ui      Run TUI tests (faster)"
	@echo "  make test-domain  Run domain picker tests"
	@echo ""
	@echo "Build:"
	@echo "  make build    Build binary"
	@echo "  make run      Run without building"
	@echo "  make clean    Remove build artifacts"
	@echo "  make db-reset Delete database"

# ── Build ─────────────────────────────────────────────────────────

.PHONY: build
build:
	go build -ldflags="-s -w" -o dist/$(BINARY_NAME) ./cmd/$(BINARY_NAME)

.PHONY: build-linux build-mac build-win
build-linux:
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(BINARY_NAME)-linux-amd64 ./cmd/$(BINARY_NAME)
build-mac:
	GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o dist/$(BINARY_NAME)-darwin-arm64 ./cmd/$(BINARY_NAME)
build-win:
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(BINARY_NAME)-windows-amd64.exe ./cmd/$(BINARY_NAME)

.PHONY: build-all
build-all: build-linux build-mac build-win

# ── Dev ───────────────────────────────────────────────────────────

.PHONY: test
test:
	go test ./... -v -count=1

## Run TUI tests only (faster)
.PHONY: test-ui
test-ui:
	go test ./internal/tui/ -v -count=1

## Run just domain picker tests
.PHONY: test-domain
test-domain:
	go test ./internal/tui/ -v -count=1 -run Domain

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: db-reset
db-reset:
	rm -f ~/.crucible/crucible.db

.PHONY: run
run:
	go run ./cmd/$(BINARY_NAME)

.PHONY: clean
clean:
	rm -rf dist/
	go clean -cache
