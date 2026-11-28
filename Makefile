GO ?= go
.PHONY: all test bench-mirror

all: test

test:
	$(GO) vet ./...
	$(GO) test ./...

bench-mirror:
	$(GO) run ./cmd/benchmirror
