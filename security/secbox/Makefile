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
	./bin/secbox -root examples/consumer
	./bin/secbox -root testdata/insecure -format sarif -output bin/insecure.sarif; test $$? -eq 1
	python3 -m json.tool bin/insecure.sarif >/dev/null
	./bin/secbox -root testdata/insecure -format json -output bin/insecure.json; test $$? -eq 1
	python3 -c 'import json; r=json.load(open("bin/insecure.json", encoding="utf-8")); assert len(r["findings"]) == 7, r'

ci: check test smoke

clean:
	rm -rf bin
