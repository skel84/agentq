SHELL := /bin/sh

GO ?= go
BINARY ?= bin/agentq
DIST_DIR ?= dist
LDFLAGS ?= -s -w
PLATFORMS ?= darwin/arm64 darwin/amd64 linux/amd64 linux/arm64

.PHONY: test smoke build dist clean

test:
	$(GO) test ./...

smoke:
	$(GO) test ./internal/parity -run TestPythonGoParitySmoke -v

build:
	mkdir -p bin
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/agentq

dist:
	mkdir -p $(DIST_DIR)
	set -e; for platform in $(PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; \
		out="$(DIST_DIR)/agentq-$${os}-$${arch}"; \
		GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o "$$out" ./cmd/agentq; \
	done

clean:
	rm -rf bin $(DIST_DIR)
