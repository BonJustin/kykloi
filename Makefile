VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X main.Version=$(VERSION)
PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin

.PHONY: all build install test cross-compile clean

all: build

build:
	go build -ldflags="$(LDFLAGS)" -o kykloi ./cmd/kykloi

install:
	@mkdir -p "$(BINDIR)"
	go build -ldflags="$(LDFLAGS)" -o "$(BINDIR)/kykloi" ./cmd/kykloi
	@echo "Installed kykloi to $(BINDIR)/kykloi"

test:
	go test ./...

cross-compile:
	@mkdir -p dist/bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/bin/kykloi-linux-amd64 ./cmd/kykloi
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o dist/bin/kykloi-linux-arm64 ./cmd/kykloi
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/bin/kykloi-darwin-amd64 ./cmd/kykloi
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o dist/bin/kykloi-darwin-arm64 ./cmd/kykloi
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/bin/kykloi-windows-amd64.exe ./cmd/kykloi
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o dist/bin/kykloi-windows-arm64.exe ./cmd/kykloi

clean:
	rm -rf ./kykloi ./dist
