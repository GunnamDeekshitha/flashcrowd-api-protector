.PHONY: all build test loadtest run clean

# Default target
all: test build

# Build the server and loadtest binaries
build:
	@echo "Building Flashcrowd API Protector..."
	@go build -o bin/server.exe ./cmd/server
	@go build -o bin/loadtest.exe ./cmd/loadtest
	@echo "Build complete! Binaries are in the bin/ directory."

# Run all unit tests and benchmarks
test:
	@echo "Running tests and benchmarks..."
	@go test -v ./...
	@go test -bench=. ./...

# Start the server locally
run:
	@echo "Starting server on port 8080..."
	@go run ./cmd/server/main.go

# Run the load test simulator
loadtest:
	@echo "Running traffic simulator..."
	@go run ./cmd/loadtest/main.go

# Clean up binaries
clean:
	@echo "Cleaning up..."
	@rm -rf bin/
