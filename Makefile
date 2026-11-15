.PHONY: build run test lint fmt clean

BIN := bin/skipbo
# Explicit package list: ./... would also pick up Go files inside web/node_modules.
PKGS := ./cmd/... ./internal/... ./web

build:
	go build -o $(BIN) ./cmd/skipbo

run:
	go run ./cmd/skipbo

test:
	go test -race $(PKGS)

lint:
	go vet $(PKGS)
	golangci-lint run

fmt:
	gofmt -w .

clean:
	rm -rf bin
