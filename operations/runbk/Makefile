.PHONY: ci check test build acceptance consumer deps

ci: check test build acceptance consumer deps

check:
	test -z "$$(gofmt -l .)"
	go vet ./...

test:
	go test -race -count=1 ./...

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags='-s -w' -o bin/runbk ./cmd/runbk

acceptance: build
	rm -rf dist
	mkdir -p dist
	./bin/runbk new deployment --service checkout --owner payments --review-date 2026-12-01 --out dist/deployment.md
	./bin/runbk check dist/deployment.md
	./bin/runbk check examples/checkout-deployment.md
	./bin/runbk check --format json examples/checkout-deployment.md | grep -q '"valid":true'
	test "$$(./bin/runbk check testdata/incomplete.md >/dev/null; echo $$?)" = 1

consumer: build
	./bin/runbk check testdata/consumer/orders-incident.md
	test "$$(./bin/runbk check testdata/consumer/stale-rollback.md >/dev/null; echo $$?)" = 1

deps:
	go mod verify
