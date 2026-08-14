# Configs
BINARY_NAME := server
BUILD_DIR   := bin
CMD_DIR     := ./cmd/server
CONFIG      := configs/config.local.json
COVERAGE    := coverage.out coverage.html

.PHONY: build run test test-coverage lint fmt vet tidy clean from-fresh

# Build the app
build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)

# run the app
run: build
	./$(BUILD_DIR)/$(BINARY_NAME) -config $(CONFIG)

# Run tests
test:
	go test -race ./...

# Run tests with coverage
test-coverage:
	go test -race -coverprofile=$(COVERAGE) ./...
	go tool cover -func=$(COVERAGE)
	go tool cover -html=$(COVERAGE) -o coverage.html
	@echo "Coverage report: coverage.html"

# Run linter
lint:
	golangci-lint run ./...

# Format go files
fmt:
	gofmt -l -w .

# Run vetting
vet:
	go vet ./...

# Tidy go.mod/go.sum
tidy:
	go mod tidy

# Remove build and coverage artifacts
clean:
	rm -rf $(BUILD_DIR) $(COVERAGE)

from-fresh:
	rm -rf .git/
	find . -type f -iname 'README*' -delete
	rm LICENSE
