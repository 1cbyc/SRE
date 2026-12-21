.PHONY: check test build examples deps ci

ci: check test build deps examples

check:
	test -z "$$(gofmt -l .)"
	go vet ./...
	cd examples/node && npm run build
	cd examples/python && uv run python -m compileall -q query.py

test:
	go test -race -count=1 ./...

build:
	go build -trimpath -o bin/tstkit ./cmd/tstkit

examples: build
	./bin/tstkit -- go run ./examples/go
	./bin/tstkit -- uv run --project examples/python python examples/python/query.py
	./bin/tstkit -- npm --prefix examples/node run query

deps:
	go mod verify
	cd examples/python && uv lock --check
	cd examples/node && npm ci --ignore-scripts
	cd examples/node && npm audit --audit-level=high
