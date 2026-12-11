.PHONY: run build test lint tidy clean
run:
	go run ./cmd
build:
	go build -o ranga-tui ./cmd
test:
	go test ./...
lint:
	go vet ./...
tidy:
	go mod tidy
clean:
	rm -rf ranga-tui
