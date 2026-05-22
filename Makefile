.PHONY: build test lint install clean

BINARY := eth-node-health
CMD    := ./cmd/eth-node-health

build:
	go build -ldflags="-s -w" -o $(BINARY) $(CMD)

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

install:
	go install $(CMD)

clean:
	rm -f $(BINARY)

# Run against a local node (quick smoke test)
run-local:
	go run $(CMD) \
		--execution-rpc http://localhost:8545 \
		--consensus-api http://localhost:5052 \
		--name local-node
