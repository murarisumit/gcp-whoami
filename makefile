# Build variables
BINARY_NAME=gcp-whoami
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION)"

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build:
	go build $(LDFLAGS) -o $(BINARY_NAME)

# Install to local bin
.PHONY: install
install: build
	mv $(BINARY_NAME) $(HOME)/.local/bin/$(BINARY_NAME) || sudo mv $(BINARY_NAME) /usr/local/bin/$(BINARY_NAME)

# Run tests
.PHONY: test
test:
	go test -v -race -coverprofile=coverage.out ./...

# Run tests with coverage report
.PHONY: coverage
coverage: test
	go tool cover -html=coverage.out

# Clean build artifacts
.PHONY: clean
clean:
	rm -f $(BINARY_NAME)
	rm -f coverage.out
	rm -rf dist/

# Run linter
.PHONY: lint
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run

# Format code
.PHONY: fmt
fmt:
	go fmt ./...
	go vet ./...

# Cross-compile for multiple platforms
.PHONY: build-all
build-all: clean
	@mkdir -p dist
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-darwin-amd64
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-darwin-arm64
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-linux-amd64
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-linux-arm64
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-windows-amd64.exe

# Create release archives
.PHONY: release
release: build-all
	cd dist && tar czf $(BINARY_NAME)-darwin-amd64.tar.gz $(BINARY_NAME)-darwin-amd64
	cd dist && tar czf $(BINARY_NAME)-darwin-arm64.tar.gz $(BINARY_NAME)-darwin-arm64
	cd dist && tar czf $(BINARY_NAME)-linux-amd64.tar.gz $(BINARY_NAME)-linux-amd64
	cd dist && tar czf $(BINARY_NAME)-linux-arm64.tar.gz $(BINARY_NAME)-linux-arm64
	cd dist && zip $(BINARY_NAME)-windows-amd64.zip $(BINARY_NAME)-windows-amd64.exe

# Run the binary
.PHONY: run
run: build
	./$(BINARY_NAME)

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  all        - Build the binary (default)"
	@echo "  build      - Build the binary"
	@echo "  install    - Install to local bin directory"
	@echo "  test       - Run tests with race detection"
	@echo "  coverage   - Generate and view test coverage"
	@echo "  clean      - Remove build artifacts"
	@echo "  lint       - Run linter"
	@echo "  fmt        - Format and vet code"
	@echo "  build-all  - Cross-compile for all platforms"
	@echo "  release    - Create release archives"
	@echo "  run        - Build and run"
	@echo "  help       - Show this help message"
