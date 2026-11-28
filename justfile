# Usage: just <recipe>   e.g. just test, just test-year 2025, just check

# Pre-commit gate: fmt, vet, test.
check: fmt vet test

# Format all packages.
fmt:
    go fmt ./...

# Vet all packages.
vet:
    go vet ./...

# Test all years.
test:
    go test ./...

# Test one year: just test-year 2025
test-year year:
    go test ./{{year}}/...

# Test one day: just test-day 2025 day01
test-day year day:
    go test ./{{year}}/{{day}}

# Run one day: just run 2025 day01
run year day:
    go run ./cmd/aoc{{year}} {{day}}

# Build all packages.
build:
    go build ./...

# Clean build cache.
clean:
    go clean