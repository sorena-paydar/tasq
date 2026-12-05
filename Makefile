BINARY := bin/tasq
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build run test vet lint fmt clean demo

build: ## Build the tasq binary into bin/
	go build -ldflags "-s -w -X main.version=$(VERSION)" -o $(BINARY) .

run: ## Run tasq directly via go run
	go run .

test: ## Run the test suite
	go test ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Check formatting (gofmt -l fails the build if anything is unformatted)
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

lint: ## Run golangci-lint (must be installed separately: https://golangci-lint.run/welcome/install/)
	golangci-lint run

clean: ## Remove build artifacts
	rm -rf bin/

demo: ## Re-record demo/demo.gif (requires vhs: brew install vhs)
	vhs demo/demo.tape
