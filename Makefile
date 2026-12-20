VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X main.Version=$(VERSION)

.PHONY: all build install test cross-compile clean

all: build

build:
	go build -ldflags="$(LDFLAGS)" -o kykloi ./cmd/kykloi

install: build
	@INSTALL_PATH=$$(which kykloi 2>/dev/null || echo "$$HOME/.local/bin/kykloi"); \
	mkdir -p "$$(dirname "$$INSTALL_PATH")"; \
	cp ./kykloi "$$INSTALL_PATH"; \
	echo "Installed kykloi to $$INSTALL_PATH"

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
	rm -rf ./kykloi ./dist/bin
