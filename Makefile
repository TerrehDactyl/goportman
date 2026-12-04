
GO      ?= go
BINARY  := goportman

VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
GIT_HASH   := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_USER := $(shell id -un)
BUILD_DATE := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')

LDFLAGS := -X main.version=$(VERSION) \
           -X main.gitHash=$(GIT_HASH) \
           -X main.buildUser=$(BUILD_USER) \
           -X main.buildDate=$(BUILD_DATE)

.PHONY: all build run test vet fmt clean info

all: build

build:
	$(GO) build -ldflags "$(LDFLAGS)" -o $(BINARY) .

run:
	$(GO) run .

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

clean:
	rm -f $(BINARY)

info:
	@echo "Version:    $(VERSION)"
	@echo "Git hash:   $(GIT_HASH)"
	@echo "Build user: $(BUILD_USER)"
	@echo "Build date: $(BUILD_DATE)"
