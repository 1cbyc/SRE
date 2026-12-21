.PHONY: ci check test build acceptance

ci: check test build acceptance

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
	tmp="$$(mktemp -d)"; trap 'rm -rf "$$tmp"' EXIT; cp -R examples/consumer/. "$$tmp"; cp examples/consumer/platform.v1.json "$$tmp/platform.json"; ./bin/plat update -dir "$$tmp"; ./bin/plat update -write -dir "$$tmp"; ./bin/plat check -dir "$$tmp"
	go mod verify
