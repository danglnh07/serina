build:
	go build -o serina .

test:
	go test ./...

test-verbose:
	go test ./... -v

.PHONY: build test test-verbose
