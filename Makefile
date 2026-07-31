.PHONY: build test clean run lint

BINARY=bin/spreadwatch

build:
	go build -ldflags="-s -w" -o $(BINARY) cmd/spreadwatch/main.go

test:
	go test -v -race ./...

# sometimes linter hangs on ci, run locally
lint:
	golangci-lint run ./...

clean:
	rm -rf bin/

# config.yaml must be present locally
run:
	go run cmd/spreadwatch/main.go -config config.yaml
