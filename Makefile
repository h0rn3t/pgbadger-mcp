BINARY := pgbadger-mcp
VERSION := 0.1.0

.PHONY: build install test clean

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY) ./cmd/pgbadger-mcp/

install:
	go build -ldflags "-X main.version=$(VERSION)" -o /usr/local/bin/$(BINARY) ./cmd/pgbadger-mcp/

test:
	go test ./...

clean:
	rm -f $(BINARY)
