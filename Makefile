.PHONY: build run test lint fmt clean

BIN := bin/skipbo

build:
	go build -o $(BIN) ./cmd/skipbo

run:
	go run ./cmd/skipbo

test:
	go test -race ./...

lint:
	go vet ./...
	golangci-lint run

fmt:
	gofmt -w .

clean:
	rm -rf bin
