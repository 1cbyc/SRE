.PHONY: check test build smoke ci clean

check:
	test -z "$$(gofmt -l .)"
	go vet ./...

test:
	go test -race -count=1 ./...

build:
	CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o bin/secbox ./cmd/secbox

smoke: build
	./bin/secbox -root testdata/clean
	./bin/secbox -root testdata/insecure -format sarif -output bin/insecure.sarif; test $$? -eq 1
	python3 -m json.tool bin/insecure.sarif >/dev/null

ci: check test smoke

clean:
	rm -rf bin
