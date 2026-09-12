.PHONY: check test build policy compose image-smoke ci

check:
	test -z "$$(gofmt -l $$(find . -name '*.go' -type f))"
	go vet ./...

test:
	go test -race ./...

build:
	mkdir -p bin
	go build -trimpath -o bin/dockcheck ./cmd/dockcheck

policy: build
	./bin/dockcheck examples/go/Dockerfile examples/python/Dockerfile examples/node/Dockerfile

compose:
	docker compose -f compose/dependencies.yml config --quiet

image-smoke: policy
	go run ./cmd/smoke

ci: check test policy compose
