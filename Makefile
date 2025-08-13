build:
	go build -o bin/spreadwatch cmd/spreadwatch/main.go

test:
	go test ./...
