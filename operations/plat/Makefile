.PHONY: check test build acceptance

check:
	test -z "$$(gofmt -l .)"
	go vet ./...

test:
	go test -race -count=1 ./...

build:
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -o bin/plat ./cmd/plat

acceptance: build
	./bin/plat plan -name checkout -stack go -capabilities api,security -dir /tmp/plat-consumer
	./bin/plat check -dir examples/consumer
