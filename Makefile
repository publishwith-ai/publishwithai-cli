VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
GOFLAGS := -trimpath -ldflags="-s -w -X main.version=$(VERSION)"

.PHONY: build test vet clean

build:
	go build $(GOFLAGS) -o publishwithai ./cmd/publishwithai

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -f publishwithai
