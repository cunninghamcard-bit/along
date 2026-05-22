.PHONY: build test fmt lint check clean

build:
	go build -ldflags "-X main.version=$$(git rev-parse --short HEAD 2>/dev/null || echo dev)" -o along ./cmd/along

test:
	go test ./...

fmt:
	go fmt ./...

lint:
	golangci-lint run ./...

check: fmt test build

clean:
	rm -f along coverage.out
