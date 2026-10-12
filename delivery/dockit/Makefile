.PHONY: check test build policy compose compose-smoke image-smoke acceptance ci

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

compose-smoke: compose
	go run ./cmd/compose-smoke

image-smoke: policy
	go run ./cmd/smoke

acceptance: image-smoke compose-smoke

ci: check test policy compose
