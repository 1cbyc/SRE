.PHONY: check test integration build

check:
	test -z "$$(gofmt -l .)"
	go vet ./...

test:
	go test -race -count=1 ./...

integration:
	go test -race -count=1 -tags=integration ./internal/migrations

build:
	CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/service ./cmd/service
	CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/migrate ./cmd/migrate
