.PHONY: lint test demo build

lint:
	go vet ./...

test:
	go test ./...

demo:
	go run ./cmd/repostats --sample

build:
	go build ./cmd/repostats
