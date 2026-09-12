.PHONY: build check ci test

build:
	go build -trimpath -o bin/cicheck ./cmd/cicheck

check:
	test -z "$$(gofmt -l .)"
	go vet ./...

test:
	go test -race -count=1 ./...

ci: check test
	go run ./cmd/cicheck .github/workflows/go.yml .github/workflows/python.yml .github/workflows/node.yml
	go mod verify
