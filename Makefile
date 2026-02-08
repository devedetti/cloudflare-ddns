# Binary name
BINARY_NAME=cloudflare-ddns

# Version info (can be overridden)
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DATE=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Build flags
LDFLAGS=-ldflags "-s -w -X 'main.Version=$(VERSION)' -X 'main.BuildDate=$(BUILD_DATE)' -X 'main.GitCommit=$(GIT_COMMIT)'"
STATIC_LDFLAGS=-ldflags "-s -w -extldflags '-static' -X 'main.Version=$(VERSION)' -X 'main.BuildDate=$(BUILD_DATE)' -X 'main.GitCommit=$(GIT_COMMIT)'"

.PHONY: all build build-static build-linux-amd64 build-linux-arm64 clean install test help version checksums

# Default target
all: build

# Build for current platform (dynamic)
build:
	@echo "Building $(BINARY_NAME) $(VERSION)..."
	go build $(LDFLAGS) -o $(BINARY_NAME) .
	@echo "Binary size: $$(ls -lh $(BINARY_NAME) | awk '{print $$5}')"

# Build static binary for current platform
build-static:
	@echo "Building static $(BINARY_NAME) $(VERSION)..."
	CGO_ENABLED=0 go build -a -trimpath $(STATIC_LDFLAGS) -o $(BINARY_NAME) .
	@echo "Binary size: $$(ls -lh $(BINARY_NAME) | awk '{print $$5}')"
	@echo "Verifying static binary..."
	@file $(BINARY_NAME) | grep -q "statically linked" && echo "✓ Static binary confirmed" || echo "✗ Not a static binary"

# Build for Linux AMD64 (static)
build-linux-amd64:
	@echo "Building for Linux AMD64..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -trimpath $(STATIC_LDFLAGS) -o $(BINARY_NAME)-linux-amd64 .
	@ls -lh $(BINARY_NAME)-linux-amd64

# Build for Linux ARM64 (static)
build-linux-arm64:
	@echo "Building for Linux ARM64..."
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -a -trimpath $(STATIC_LDFLAGS) -o $(BINARY_NAME)-linux-arm64 .
	@ls -lh $(BINARY_NAME)-linux-arm64

# Build all release binaries
build-all: build-linux-amd64 build-linux-arm64
	@echo "All binaries built successfully!"
	@ls -lh $(BINARY_NAME)-*

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME)-linux-*
	rm -f *.sha256
	rm -f coverage.out coverage.html *.coverprofile

# Install to local system
install: build-static
	@echo "Installing $(BINARY_NAME) to /usr/local/bin..."
	sudo cp $(BINARY_NAME) /usr/local/bin/
	sudo chmod +x /usr/local/bin/$(BINARY_NAME)
	@echo "✓ Installed successfully"

# Run basic tests (currently none, placeholder)
test:
	@echo "Running tests..."
	go test -v ./...
	@echo "Running validation checks..."
	go vet ./...
	go fmt ./...

# Show version info
version:
	@echo "Version: $(VERSION)"
	@echo "Build Date: $(BUILD_DATE)"
	@echo "Git Commit: $(GIT_COMMIT)"

# Generate checksums for release binaries
checksums:
	@echo "Generating checksums..."
	@for binary in $(BINARY_NAME)-linux-*; do \
		if [ -f "$$binary" ]; then \
			sha256sum "$$binary" > "$$binary.sha256"; \
			echo "✓ $$binary.sha256"; \
		fi \
	done

# Show help
help:
	@echo "Available targets:"
	@echo "  make build              - Build binary for current platform"
	@echo "  make build-static       - Build static binary for current platform"
	@echo "  make build-linux-amd64  - Build static binary for Linux AMD64"
	@echo "  make build-linux-arm64  - Build static binary for Linux ARM64"
	@echo "  make build-all          - Build all release binaries"
	@echo "  make clean              - Remove build artifacts"
	@echo "  make install            - Install to /usr/local/bin"
	@echo "  make test               - Run tests and checks"
	@echo "  make version            - Show version information"
	@echo "  make checksums          - Generate SHA256 checksums"
	@echo "  make help               - Show this help"
