.PHONY: test test-verbose test-coverage test-coverage-html test-race test-unit test-integration clean help

# Default test target
test:
	@echo "Running all tests..."
	@go test ./... -v

# Run tests with verbose output
test-verbose:
	@echo "Running tests with verbose output..."
	@go test ./... -v -run .

# Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	@go test ./... -cover -v

# Run tests with coverage and generate HTML report
test-coverage-html:
	@echo "Running tests and generating coverage report..."
	@go test ./... -v -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with race detector
test-race:
	@echo "Running tests with race detector..."
	@go test ./... -race -v

# Run only unit tests (exclude integration tests)
test-unit:
	@echo "Running unit tests..."
	@go test -short ./...

# Run only repository tests
test-repo:
	@echo "Running repository tests..."
	@go test ./repository/... -v

# Run only service tests
test-service:
	@echo "Running service tests..."
	@go test ./service/... -v

# Run only controller tests
test-controller:
	@echo "Running controller tests..."
	@go test ./controller/... -v

# Run only helper tests
test-helper:
	@echo "Running helper tests..."
	@go test ./helper/... -v

# Run test with specific function
test-func:
	@echo "Usage: make test-func FUNC=TestName"
	@echo "Example: make test-func FUNC=TestCreateUser_Success"
	@go test -run $(FUNC) ./...

# Benchmark tests
bench:
	@echo "Running benchmarks..."
	@go test ./... -bench=. -benchmem

# Check test dependencies
test-deps:
	@echo "Checking test dependencies..."
	@go list -t ./...

# Clean up test artifacts
clean:
	@echo "Cleaning test artifacts..."
	@rm -f coverage.out coverage.html
	@go clean -testcache
	@echo "Cleaned!"

# Run tests with custom timeout
test-timeout:
	@echo "Usage: make test-timeout TIMEOUT=30s"
	@go test ./... -timeout $(TIMEOUT) -v

# Generate test report in JSON format
test-json:
	@echo "Running tests and generating JSON report..."
	@go test ./... -v -json > test-report.json
	@echo "Test report generated: test-report.json"

# Run go vet and go fmt check
lint:
	@echo "Running golint..."
	@go vet ./...
	@go fmt ./...

# Help
help:
	@echo "Available targets:"
	@echo "  make test              - Run all tests"
	@echo "  make test-verbose      - Run tests with verbose output"
	@echo "  make test-coverage     - Run tests with coverage"
	@echo "  make test-coverage-html - Run tests and generate HTML coverage report"
	@echo "  make test-race         - Run tests with race detector"
	@echo "  make test-unit         - Run unit tests only"
	@echo "  make test-repo         - Run repository tests"
	@echo "  make test-service      - Run service tests"
	@echo "  make test-controller   - Run controller tests"
	@echo "  make test-helper       - Run helper tests"
	@echo "  make test-func FUNC=   - Run specific test function"
	@echo "  make bench             - Run benchmarks"
	@echo "  make test-deps         - Check test dependencies"
	@echo "  make clean             - Clean test artifacts"
	@echo "  make test-timeout      - Run tests with custom timeout"
	@echo "  make test-json         - Generate JSON test report"
	@echo "  make lint              - Run linters"
	@echo "  make help              - Show this help message"
