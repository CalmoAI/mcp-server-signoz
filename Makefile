# Signoz MCP Server Makefile

# Variables
BINARY_NAME=signoz-mcp-server
VERSION=1.0.0
BUILD_DIR=bin
GO_VERSION=1.22
DOCKER_TAG=$(BINARY_NAME):$(VERSION)

# Build flags
BUILD_FLAGS=-ldflags="-s -w -X main.version=$(VERSION)"
BUILD_FLAGS_DEBUG=-race

# Go commands
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# Default target
.PHONY: all
all: clean test build

# Build the binary
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) cmd/server/main.go
	@echo "Built $(BUILD_DIR)/$(BINARY_NAME)"

# Build debug version with race detection
.PHONY: build-debug
build-debug:
	@echo "Building debug version of $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(BUILD_FLAGS_DEBUG) -o $(BUILD_DIR)/$(BINARY_NAME)-debug cmd/server/main.go
	@echo "Built $(BUILD_DIR)/$(BINARY_NAME)-debug"

# Cross-compile for multiple platforms
.PHONY: build-cross
build-cross:
	@echo "Cross-compiling for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	
	# Linux amd64
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 cmd/server/main.go
	
	# Linux arm64
	GOOS=linux GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 cmd/server/main.go
	
	# macOS amd64
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 cmd/server/main.go
	
	# macOS arm64
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 cmd/server/main.go
	
	# Windows amd64
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe cmd/server/main.go
	
	@echo "Cross-compilation complete. Binaries available in $(BUILD_DIR)/"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@echo "Cleaned"

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	@echo "Tests completed"

# Run tests with coverage report
.PHONY: test-cover
test-cover: test
	@echo "Generating coverage report..."
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests in short mode
.PHONY: test-short
test-short:
	@echo "Running short tests..."
	$(GOTEST) -short ./...

# Run benchmarks
.PHONY: benchmark
benchmark:
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# Lint the code
.PHONY: lint
lint:
	@echo "Running linters..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint run ./...
	@echo "Linting completed"

# Format the code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...
	@echo "Formatting completed"

# Vet the code
.PHONY: vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...
	@echo "Vetting completed"

# Run security scanner
.PHONY: security
security:
	@echo "Running security scanner..."
	@which gosec > /dev/null || (echo "gosec not installed. Run: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest" && exit 1)
	gosec ./...
	@echo "Security scan completed"

# Check for updates to dependencies
.PHONY: deps-update
deps-update:
	@echo "Checking for dependency updates..."
	$(GOGET) -u ./...
	$(GOMOD) tidy
	@echo "Dependencies updated"

# Verify dependencies
.PHONY: deps-verify
deps-verify:
	@echo "Verifying dependencies..."
	$(GOMOD) verify
	@echo "Dependencies verified"

# Tidy dependencies
.PHONY: deps-tidy
deps-tidy:
	@echo "Tidying dependencies..."
	$(GOMOD) tidy
	@echo "Dependencies tidied"

# Download dependencies
.PHONY: deps-download
deps-download:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	@echo "Dependencies downloaded"

# Run the server in development mode
.PHONY: run
run: build
	@echo "Running $(BINARY_NAME) in development mode..."
	@export SIGNOZ_MCP_LOG_LEVEL=debug && \
	export SIGNOZ_MCP_SIGNOZ_URL=http://localhost:3301 && \
	$(BUILD_DIR)/$(BINARY_NAME)

# Install the binary to GOPATH/bin
.PHONY: install
install:
	@echo "Installing $(BINARY_NAME)..."
	$(GOCMD) install $(BUILD_FLAGS) cmd/server/main.go
	@echo "Installed $(BINARY_NAME) to $(GOPATH)/bin"

# Generate documentation
.PHONY: docs
docs:
	@echo "Generating documentation..."
	@which godoc > /dev/null || (echo "godoc not installed. Run: go install golang.org/x/tools/cmd/godoc@latest" && exit 1)
	@echo "Documentation server will be available at http://localhost:6060"
	godoc -http=:6060

# Check Go version
.PHONY: check-go-version
check-go-version:
	@echo "Checking Go version..."
	@go_version=$$($(GOCMD) version | cut -d' ' -f3 | cut -d'o' -f2); \
	required_version=$(GO_VERSION); \
	if [ "$$(printf '%s\n' "$$required_version" "$$go_version" | sort -V | head -n1)" != "$$required_version" ]; then \
		echo "Go version $$go_version is less than required $$required_version"; \
		exit 1; \
	else \
		echo "Go version $$go_version is compatible"; \
	fi

# Pre-commit checks
.PHONY: pre-commit
pre-commit: check-go-version fmt vet lint test-short
	@echo "Pre-commit checks completed successfully"

# CI pipeline
.PHONY: ci
ci: check-go-version deps-download fmt vet lint security test build
	@echo "CI pipeline completed successfully"

# Create release archives
.PHONY: release
release: build-cross
	@echo "Creating release archives..."
	@mkdir -p $(BUILD_DIR)/releases
	
	# Create archives for each platform
	@cd $(BUILD_DIR) && \
	tar -czf releases/$(BINARY_NAME)-$(VERSION)-linux-amd64.tar.gz $(BINARY_NAME)-linux-amd64 && \
	tar -czf releases/$(BINARY_NAME)-$(VERSION)-linux-arm64.tar.gz $(BINARY_NAME)-linux-arm64 && \
	tar -czf releases/$(BINARY_NAME)-$(VERSION)-darwin-amd64.tar.gz $(BINARY_NAME)-darwin-amd64 && \
	tar -czf releases/$(BINARY_NAME)-$(VERSION)-darwin-arm64.tar.gz $(BINARY_NAME)-darwin-arm64 && \
	zip releases/$(BINARY_NAME)-$(VERSION)-windows-amd64.zip $(BINARY_NAME)-windows-amd64.exe
	
	@echo "Release archives created in $(BUILD_DIR)/releases/"

# Docker build
.PHONY: docker-build
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_TAG) .
	@echo "Docker image built: $(DOCKER_TAG)"

# Docker run
.PHONY: docker-run
docker-run: docker-build
	@echo "Running Docker container..."
	docker run --rm -it \
		-e SIGNOZ_MCP_SIGNOZ_URL=http://host.docker.internal:3301 \
		$(DOCKER_TAG)

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build          - Build the binary"
	@echo "  build-debug    - Build debug version with race detection"
	@echo "  build-cross    - Cross-compile for multiple platforms"
	@echo "  clean          - Clean build artifacts"
	@echo "  test           - Run tests with race detection and coverage"
	@echo "  test-cover     - Run tests and generate coverage report"
	@echo "  test-short     - Run tests in short mode"
	@echo "  benchmark      - Run benchmarks"
	@echo "  lint           - Run linters"
	@echo "  fmt            - Format code"
	@echo "  vet            - Run go vet"
	@echo "  security       - Run security scanner"
	@echo "  deps-update    - Update dependencies"
	@echo "  deps-verify    - Verify dependencies"
	@echo "  deps-tidy      - Tidy dependencies"
	@echo "  deps-download  - Download dependencies"
	@echo "  run            - Run the server in development mode"
	@echo "  install        - Install binary to GOPATH/bin"
	@echo "  docs           - Generate and serve documentation"
	@echo "  pre-commit     - Run pre-commit checks"
	@echo "  ci             - Run CI pipeline"
	@echo "  release        - Create release archives"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  help           - Show this help message"

# Default target when no target is specified
.DEFAULT_GOAL := help