test:
	go test ./...

test-verbose:
	go test ./... -v

.PHONY: test test-verbose
