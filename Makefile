.PHONY: build test clean docker lint run

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOMOD=$(GOCMD) mod

# Binary name
BINARY_NAME=compactor-orgmapper

# Docker parameters
DOCKER_IMAGE=compactor-orgmapper
DOCKER_TAG=latest

# Build the binary
build:
	$(GOBUILD) -o $(BINARY_NAME) -v .

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html

# Download dependencies
deps:
	$(GOMOD) download

# Tidy dependencies
tidy:
	$(GOMOD) tidy

# Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

# Build docker image
docker:
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

# Run locally with default config
run: build
	./$(BINARY_NAME) --config config.yaml

# Generate mocks (if needed)
generate:
	$(GOCMD) generate ./...

# Format code
fmt:
	$(GOCMD) fmt ./...

# Verify dependencies
verify:
	$(GOMOD) verify
