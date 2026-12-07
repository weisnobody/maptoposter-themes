# m2p-themes — build / test / run

BINARY_EXAMPLES := examples
BINARY_CONVERT  := convert
BIN_DIR         :=./bin
MAIN_EXAMPLES   :=./cmd/examples
MAIN_CONVERT    :=./cmd/convert
PKG             := ./...
GO              := go
GOFLAGS         ?=
# Pass arguments to `make run`, e.g.:
#   make run ARGS="palettes --city Copenhagen --no-extended --themes ../../themes"
#   make run ARGS="markdown --city Copenhagen --themes ../../themes"
ARGS        ?=

.DEFAULT_GOAL := help

## help: list available targets
.PHONY: help
help:
	@echo "m2p-themes targets:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'

## build: compile both binaries into ./bin
.PHONY: build
build: all

## all: compile both binaries into ./bin
.PHONY: all
all: examples convert

## examples: compile the examples binary into ./bin/examples
.PHONY: examples
examples:
	$(GO) build $(GOFLAGS) -o $(BIN_DIR)/$(BINARY_EXAMPLES) $(MAIN_EXAMPLES)

## convert: compile the convert binary into ./bin/convert
.PHONY: convert
convert:
	$(GO) build $(GOFLAGS) -o $(BIN_DIR)/$(BINARY_CONVERT) $(MAIN_CONVERT)

## run: build and run with ARGS (e.g. make run ARGS="-c Paris -C France")
.PHONY: run
run: examples
	./$(BIN_DIR)/$(BINARY_EXAMPLES) $(ARGS)

## test: run the unit test suite
.PHONY: test
test:
	$(GO) test $(GOFLAGS) $(PKG)

## test-v: run tests with verbose output
.PHONY: test-v
test-v:
	$(GO) test $(GOFLAGS) -v $(PKG)

## cover: run tests and open an HTML coverage report
.PHONY: cover
cover:
	$(GO) test $(GOFLAGS) -coverprofile=coverage.out $(PKG)
	$(GO) tool cover -html=coverage.out

## vet: run go vet
.PHONY: vet
vet:
	$(GO) vet $(PKG)

## fmt: format all Go source
.PHONY: fmt
fmt:
	$(GO) fmt $(PKG)

## fmt-check: fail if any file is not gofmt-clean
.PHONY: fmt-check
fmt-check:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Not gofmt-clean:"; echo "$$unformatted"; exit 1; \
	fi

## tidy: sync go.mod / go.sum
.PHONY: tidy
tidy:
	$(GO) mod tidy

## check: fmt-check + vet + test (CI gate)
.PHONY: check
check: fmt-check vet test

## install: install the binary into the Go bin directory
.PHONY: install
install:
	$(GO) install $(GOFLAGS) ./cmd/examples ./cmd/convert

## clean: remove the binary, coverage, and generated runtime dirs
.PHONY: clean
clean:
	rm -f $(BIN_DIR)/$(BINARY_EXAMPLES) $(BIN_DIR)/$(BINARY_CONVERT) coverage.out
