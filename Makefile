.PHONY: build test clean run

build:
	go build -o bin/spreadwatch cmd/spreadwatch/main.go

test:
	go test -v -race ./...

clean:
	rm -rf bin/

run:
	go run cmd/spreadwatch/main.go
