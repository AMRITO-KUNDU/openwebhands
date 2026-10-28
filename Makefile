# Makefile for openwebhands
# Provides common development tasks

# Version
VERSION := 0.31.0
BINARY := openwebhands

# Go parameters
GO_BUILD_FLAGS := -ldflags "-X main.Version=$(VERSION) -s -w"
GO_TEST_FLAGS := -race

# Docker parameters
DOCKER_IMAGE := ghcr.io/amrito-kundu/openwebhands
DOCKER_TAGS := $(VERSION) latest

# Platforms for cross-compilation
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

.PHONY: help check build build-all build-linux-amd64 build-linux-arm64 build-linux build-mac-intel build-mac-arm build-mac build-windows build-all-platforms clean test test-all test-e2e test-python test-race test-coverage task-success run run-debug lint fmt tidy vet deps generate release docker push install uninstall check-updates info docker-multi docker-run tag release-github update

# Default target
help:
	@echo "openwebhands - Makefile Commands"
	@echo ""
	@echo "Building:"
	@echo "  make build            - Build the main binary"
	@echo "  make build-all        - Build all Go modules"
	@echo "  make build-linux      - Build for Linux (amd64 + arm64)"
	@echo "  make build-mac        - Build for macOS (Intel + Apple Silicon)"
	@echo "  make build-windows    - Build for Windows (amd64)"
	@echo "  make build-all-platforms - Build release binaries for Linux, macOS and Windows"
	@echo ""
	@echo "Testing:"
	@echo "  make test             - Run Go tests"
	@echo "  make test-all         - Run all tests (Go + Python)"
	@echo "  make test-e2e         - Run end-to-end tests"
	@echo "  make task-success     - Run authored browser fixtures (requires Chromium)"
	@echo "  make test-coverage    - Run Go tests with coverage across modules"
	@echo ""
	@echo "Code Quality:"
	@echo "  make lint             - Run linter"
	@echo "  make fmt              - Format Go code"
	@echo "  make tidy             - Tidy Go modules"
	@echo "  make vet              - Run go vet"
	@echo ""
	@echo "Release:"
	@echo "  make release          - Build release binaries"
	@echo "  make docker           - Build Docker image"
	@echo "  make push             - Push Docker image"
	@echo ""
	@echo "Installation:"
	@echo "  make install          - Install binary to /usr/local/bin"
	@echo "  make uninstall        - Remove installed binary"
	@echo ""
	@echo "Development:"
	@echo "  make deps             - Download all dependencies"
	@echo "  make generate         - Generate code"
	@echo ""

# Build the main binary; always rebuild so local source edits cannot leave a stale executable.
build:
	go build $(GO_BUILD_FLAGS) -o $(BINARY) ./apps/cli

# Build all Go modules
build-all:
	go build all

# Build for Linux (amd64)
build-linux-amd64:
	GOOS=linux GOARCH=amd64 go build $(GO_BUILD_FLAGS) -o $(BINARY)-linux-amd64 ./apps/cli

# Build for Linux (arm64)
build-linux-arm64:
	GOOS=linux GOARCH=arm64 go build $(GO_BUILD_FLAGS) -o $(BINARY)-linux-arm64 ./apps/cli

# Build for Linux (both architectures)
build-linux: build-linux-amd64 build-linux-arm64

# Build for macOS (Intel)
build-mac-intel:
	GOOS=darwin GOARCH=amd64 go build $(GO_BUILD_FLAGS) -o $(BINARY)-mac-intel ./apps/cli

# Build for macOS (Apple Silicon)
build-mac-arm:
	GOOS=darwin GOARCH=arm64 go build $(GO_BUILD_FLAGS) -o $(BINARY)-mac-arm ./apps/cli

# Build for macOS (both architectures)
build-mac: build-mac-intel build-mac-arm

# Build for Windows
build-windows:
	GOOS=windows GOARCH=amd64 go build $(GO_BUILD_FLAGS) -o $(BINARY).exe ./apps/cli

# Build for all platforms
build-all-platforms: build-linux build-mac build-windows

# Run Go tests, per module (there is no root package in the workspace)
test:
	@for m in $$(go work edit -json | jq -r '.Use[].DiskPath'); do \
		echo "== test $$m =="; (cd $$m && go test $(GO_TEST_FLAGS) ./...) || exit 1; \
	done

# The full gate: build, vet, test. This is what CI runs (minus the smoke test).
check: build-all vet test
	@echo "all checks passed" 

# Run Go tests with coverage
test-coverage:
	@set -e; for m in $$(go work edit -json | jq -r '.Use[].DiskPath'); do \
		name=$$(basename "$$m"); profile="$${TMPDIR:-/tmp}/openwebhands-$$name-coverage.out"; \
		echo "== coverage $$m (profile: $$profile) =="; \
		(cd "$$m" && go test -coverprofile="$$profile" ./...); \
	done

# The authored task-success suite (needs a browser and a built binary)
task-success: build
	python3 scripts/task-success.py

# Run Python SDK tests using the standard library (no pytest dependency)
test-python:
	@if [ -d sdk/python ]; then cd sdk/python && python3 -m unittest discover -s tests -v; else echo "no python sdk"; fi

# Run end-to-end tests
test-e2e: build
	@echo "Running end-to-end tests..."
	python3 scripts/mcp-smoke.py ./openwebhands

# Run all tests
test-all: check test-python test-e2e

# Run linter
lint:
	golangci-lint run ./...

# Format Go code
fmt:
	find . -name '*.go' -not -path './vendor/*' -not -path './.git/*' -print0 | xargs -0 -r gofmt -s -w

# Tidy Go modules
tidy:
	go mod tidy
	cd contracts && go mod tidy && cd ..
	cd kernel && go mod tidy && cd ..
	find plugins -name "go.mod" -execdir go mod tidy \;
	cd apps/cli && go mod tidy && cd ../..

# Run go vet
vet:
	@for m in $$(go work edit -json | jq -r '.Use[].DiskPath'); do (cd $$m && go vet ./...); done

# Download all dependencies
deps:
	go mod download
	go work sync

# Generate code
generate:
	# Add any code generation commands here
	@echo "No code generation needed"

# Build release binaries
release: clean build-all-platforms

# Build Docker image
docker:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest .

# Push Docker image
push:
	@echo "Pushing Docker image..."
	docker push $(DOCKER_IMAGE):$(VERSION)
	docker push $(DOCKER_IMAGE):latest

# Install binary to /usr/local/bin
install: build
	@echo "Installing to /usr/local/bin..."
	cp $(BINARY) /usr/local/bin/$(BINARY)
	chmod +x /usr/local/bin/$(BINARY)

# Uninstall binary from /usr/local/bin
uninstall:
	@echo "Uninstalling from /usr/local/bin..."
	rm -f /usr/local/bin/$(BINARY)

# Clean build artifacts
clean:
	rm -f $(BINARY) $(BINARY)-* $(BINARY).exe
	rm -rf bin/ dist/ coverage.out coverage.html
	docker rmi $(DOCKER_IMAGE) 2>/dev/null || true

# Run the application
run: build
	./$(BINARY)

# Run with debug logging
run-debug: build
	DEBUG=true LOG_LEVEL=debug ./$(BINARY)

# Run tests with race detector
test-race:
	$(MAKE) GO_TEST_FLAGS=-race test

# Check for dependency updates
check-updates:
	go list -m -u all | grep -v "^module" | grep -v "^go"

# Print environment information
info:
	@echo "openwebhands Build Information"
	@echo "Version: $(VERSION)"
	@echo "Go version: $(shell go version)"
	@echo "Git commit: $(shell git rev-parse --short HEAD 2>/dev/null || echo 'N/A')"
	@echo "Git branch: $(shell git branch --show-current 2>/dev/null || echo 'N/A')"
	@echo "Build time: $(shell date)"
	@echo ""
	@echo "Go workspace modules:"
	@go work edit -json | jq -r '.[] | .Use[]' 2>/dev/null || go work edit

# Build all Docker platforms
docker-multi:
	@echo "Building multi-platform Docker image..."
	docker buildx build --platform $(PLATFORMS) -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest --push .

# Run in Docker
docker-run:
	docker run -it --rm -p 8080:8080 -v $(PWD):/app -w /app $(DOCKER_IMAGE):latest

# Tag a new version (for maintainers)
tag:
	@echo "Tagging version $(VERSION)..."
	git tag v$(VERSION)
	git push origin v$(VERSION)

# Create GitHub release (for maintainers)
release-github:
	@echo "Creating GitHub release..."
	gh release create v$(VERSION) --notes "Release v$(VERSION)" --title "v$(VERSION)"
	@echo "Uploading binaries..."
	gh release upload v$(VERSION) $(BINARY)-linux-amd64
	gh release upload v$(VERSION) $(BINARY)-linux-arm64
	gh release upload v$(VERSION) $(BINARY)-mac-intel
	gh release upload v$(VERSION) $(BINARY)-mac-arm
	gh release upload v$(VERSION) $(BINARY).exe
	gh release upload v$(VERSION) LICENSE

# Update dependencies
update:
	go get -u ./...
	go mod tidy
	make tidy
