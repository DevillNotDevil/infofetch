# SPDX-License-Identifier: GPL-3.0-only
# Copyright (C) 2026 Devill

GO        ?= go
BINARY    := infofetch
VERSION   ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo 1.0.0)
COMMIT    ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
PREFIX    ?= /usr/local
BINDIR    ?= $(PREFIX)/bin
MANDIR    ?= $(PREFIX)/share/man/man1

LDFLAGS := -s -w \
	-X github.com/DevillNotDevil/infofetch/internal/version.Version=$(VERSION) \
	-X github.com/DevillNotDevil/infofetch/internal/version.Commit=$(COMMIT) \
	-X github.com/DevillNotDevil/infofetch/internal/version.BuildDate=$(BUILD_DATE)

SOURCES := $(shell find cmd internal -name '*.go')

.PHONY: all build test vet fmt fmt-check check install uninstall clean cross license-check run

all: build

build: bin/$(BINARY)

bin/$(BINARY): $(SOURCES) go.mod
	@mkdir -p bin
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $@ ./cmd/infofetch

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w ./cmd ./internal

fmt-check:
	@out="$$(gofmt -l ./cmd ./internal)"; \
	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

check: fmt-check vet test

install: build
	@mkdir -p "$(DESTDIR)$(BINDIR)" "$(DESTDIR)$(MANDIR)"
	install -m 0755 bin/$(BINARY) "$(DESTDIR)$(BINDIR)/$(BINARY)"
	install -m 0644 man/$(BINARY).1 "$(DESTDIR)$(MANDIR)/$(BINARY).1"

uninstall:
	rm -f "$(DESTDIR)$(BINDIR)/$(BINARY)" "$(DESTDIR)$(MANDIR)/$(BINARY).1"

cross:
	@mkdir -p dist
	@for pair in linux/amd64 linux/arm64 linux/386 darwin/amd64 darwin/arm64 windows/amd64 freebsd/amd64; do \
		os=$${pair%/*}; arch=$${pair#*/}; out=dist/$(BINARY)-$$os-$$arch; \
		if [ "$$os" = windows ]; then out=$$out.exe; fi; \
		echo "building $$out"; \
		GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $$out ./cmd/infofetch || exit 1; \
	done

license-check:
	@missing=$$(find cmd internal -name '*.go' -exec grep -L 'SPDX-License-Identifier: GPL-3.0-only' {} +); \
	if [ -n "$$missing" ]; then echo "missing SPDX headers:"; echo "$$missing"; exit 1; fi
	@echo "SPDX headers present"

run:
	$(GO) run ./cmd/infofetch

clean:
	rm -rf bin dist
