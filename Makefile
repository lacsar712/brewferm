.PHONY: build test run
build:
	go build ./...
test:
	go test ./... -count=1
run:
	go run ./cmd/brewferm