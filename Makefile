BINARY_NAME=cisco-quiz
GOARCH=$(shell go env GOARCH)
GOOS=$(shell go env GOOS)

# Build for current platform
.PHONY: build
build:
	go build -ldflags="-s -w" -o dist/$(BINARY_NAME) ./cmd/cisco-quiz

# Cross-compile
.PHONY: build-linux build-mac build-win
build-linux:
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(BINARY_NAME)-linux-amd64 ./cmd/cisco-quiz
build-mac:
	GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o dist/$(BINARY_NAME)-darwin-arm64 ./cmd/cisco-quiz
build-win:
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o dist/$(BINARY_NAME)-windows-amd64.exe ./cmd/cisco-quiz

# All platforms
.PHONY: build-all
build-all: build-linux build-mac build-win

# Test
.PHONY: test
test:
	go test ./... -v -count=1

# Lint
.PHONY: lint
lint:
	golangci-lint run ./...

# Database
.PHONY: db-reset
db-reset:
	rm -f ~/.cisco-quiz/cisco-quiz.db

# Run
.PHONY: run
run:
	go run ./cmd/cisco-quiz

# Clean
.PHONY: clean
clean:
	rm -rf dist/
	go clean -cache
