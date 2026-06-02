BINARY_NAME=cisco-quiz
GOARCH=$(shell go env GOARCH)
GOOS=$(shell go env GOOS)

# ── Quick start ──────────────────────────────────────────────────

default: quiz

## Just take a quiz (builds + runs, 10 questions)
.PHONY: quiz
quiz: build
	./dist/$(BINARY_NAME) quiz -n 10

## Quiz with all domains (20 questions, default)
.PHONY: play
play: build
	./dist/$(BINARY_NAME) quiz

## Exam simulation (full 120 min, 100 questions)
.PHONY: exam
exam: build
	./dist/$(BINARY_NAME) exam

## Re-import all questions from sources
.PHONY: seed
seed: build
	./dist/$(BINARY_NAME) seed --source questions/sources

## View stats
.PHONY: stats
stats: build
	./dist/$(BINARY_NAME) progress

## Show this help
.PHONY: help
help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Quick:"
	@echo "  make quiz     Build + quiz (10 questions, domain picker)"
	@echo "  make play     Build + quiz (default 20, domain picker)"
	@echo "  make seed     Re-import questions"
	@echo "  make stats    View progress"
	@echo ""
	@echo "Build:"
	@echo "  make build    Build binary"
	@echo "  make run      Run without building"
	@echo ""
	@echo "Testing:"
	@echo "  make test         Run all tests"
	@echo "  make test-ui      Run TUI tests (domain picker + quiz)"
	@echo "  make test-domain  Run just domain picker tests"
	@echo ""
	@echo "Dev:"
	@echo "  make lint     Run linter"
	@echo "  make clean    Remove build artifacts"
	@echo "  make db-reset Delete database"

# ── Build ─────────────────────────────────────────────────────────

.PHONY: build
build:
	go build -ldflags="-s -w" -o dist/$(BINARY_NAME) ./cmd/cisco-quiz

.PHONY: build-linux build-mac build-win
build-linux:
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(BINARY_NAME)-linux-amd64 ./cmd/cisco-quiz
build-mac:
	GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o dist/$(BINARY_NAME)-darwin-arm64 ./cmd/cisco-quiz
build-win:
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(BINARY_NAME)-windows-amd64.exe ./cmd/cisco-quiz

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
	rm -f ~/.cisco-quiz/cisco-quiz.db

.PHONY: run
run:
	go run ./cmd/cisco-quiz

.PHONY: clean
clean:
	rm -rf dist/
	go clean -cache
