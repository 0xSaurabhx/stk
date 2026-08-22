# STK CLI - Makefile
# Cross-compilation with UPX compression for minimal binary size

# Build variables
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS = -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

# Output directory
BUILD_DIR = build/bin
PLATFORMS = linux/amd64 darwin/amd64 darwin/arm64 windows/amd64

.PHONY: all build clean test lint fmt vet upx build-all release

# Default: build for current platform
all: build

# Build for current platform
build:
	@echo "Building stk for $(shell go env GOOS)/$(shell go env GOARCH)..."
	go build -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/stk .
	@echo "✓ Built: $(BUILD_DIR)/stk"

# Build with UPX compression
upx: build
	@echo "Compressing with UPX..."
	upx --best --lzma $(BUILD_DIR)/stk || echo "⚠ UPX not found, skipping compression"
	@echo "✓ Compressed: $(BUILD_DIR)/stk"

# Build for all platforms
build-all:
	@mkdir -p $(BUILD_DIR)
	@for platform in $(PLATFORMS); do \
		GOOS=$${platform%/*} GOARCH=$${platform#*/} \
		go build -ldflags="$(LDFLAGS)" \
		-o $(BUILD_DIR)/stk-$${platform%/*}-$${platform#*/} . ; \
		echo "✓ Built: stk-$${platform%/*}-$${platform#*/}"; \
	done

# Release build: cross-compile + UPX compress
release: build-all
	@echo "Compressing binaries with UPX..."
	@for binary in $(BUILD_DIR)/stk-*; do \
		if [ -f "$$binary" ] && [ "$$binary" != "*.exe" ]; then \
			upx --best --lzma "$$binary" 2>/dev/null || true; \
		fi; \
	done
	@echo "✓ Release build complete"
	@echo ""
	@echo "Binaries in $(BUILD_DIR):"
	@ls -lh $(BUILD_DIR)/

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run linter
lint: vet fmt
	@echo "✓ Lint checks passed"

# Format code
fmt:
	@echo "Formatting code..."
	gofmt -w -s .

# Run go vet
vet:
	@echo "Running go vet..."
	go vet ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	@echo "✓ Clean complete"

# Install locally
install:
	@echo "Installing stk..."
	go install -ldflags="$(LDFLAGS)" .
	@echo "✓ Installed to $(shell go env GOPATH)/bin/stk"

# Development build (no optimization)
dev:
	@echo "Building dev version..."
	go build -o $(BUILD_DIR)/stk-dev .
	@echo "✓ Built: $(BUILD_DIR)/stk-dev"

# Show build info
info:
	@echo "Version:  $(VERSION)"
	@echo "Commit:   $(COMMIT)"
	@echo "Date:     $(DATE)"
	@echo "Ldflags:  $(LDFLAGS)"
