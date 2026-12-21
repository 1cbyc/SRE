.PHONY: build check ci container-ci terraform-ci test

build:
	go build -trimpath -o bin/cicheck ./cmd/cicheck

check:
	test -z "$$(gofmt -l .)"
	go vet ./...

test:
	go test -race -count=1 ./...

ci: check test
	go run ./cmd/cicheck ../../.github/workflows/go.yml ../../.github/workflows/python.yml ../../.github/workflows/node.yml ../../.github/workflows/container.yml ../../.github/workflows/terraform.yml
	go mod verify

container-ci:
	docker build --tag cikit-consumer:validation examples/container
	test "$$(docker run --rm --read-only --cap-drop=ALL --security-opt=no-new-privileges cikit-consumer:validation)" = container-consumer-ok

terraform-ci:
	terraform -chdir=examples/terraform fmt -check
	terraform -chdir=examples/terraform init -backend=false -input=false
	terraform -chdir=examples/terraform validate
