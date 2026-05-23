.PHONY: build test fmt vet lint clean coverage run-column run-row all

GO ?= go
GOFMT ?= gofmt
GOLANGCI_LINT ?= golangci-lint
PKG := ./...
CMDS := .
EXAMPLES := ./examples/...

all: fmt vet test build

build:
	$(GO) build $(CMDS)

test:
	$(GO) test -race -count=1 $(PKG)

coverage:
	$(GO) test -race -count=1 -coverprofile=coverage.out $(PKG)
	$(GO) tool cover -html=coverage.out -o coverage.html

fmt:
	$(GOFMT) -l -e .
	$(GO) vet ./...

vet:
	$(GO) vet ./...

lint:
	$(GOLANGCI_LINT) run

clean:
	$(GO) clean
	rm -f coverage.out coverage.html

run-column:
	$(GO) run ./examples/column/

run-row:
	$(GO) run ./examples/row/
