.PHONY: build run test lint fmt clean e2e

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

# End-to-end tests: build the frontend and binary, then drive real browsers (see e2e/).
e2e:
	cd web && npm run build
	$(MAKE) build
	cd e2e && npm test

fmt:
	gofmt -w .

clean:
	rm -rf bin
