VERSION ?= v0.1.0
BINARY := ranga-tui

.PHONY: build test

build:
	mkdir -p bin
	go build -ldflags "-X main.version=$(VERSION)" -o bin/$(BINARY) ./cmd

test:
	go test ./...

run: build
	./bin/$(BINARY)

clean:
	rm -rf bin/$(BINARY)