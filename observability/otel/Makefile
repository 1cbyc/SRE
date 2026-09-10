SHELL := /bin/bash
.DEFAULT_GOAL := check

.PHONY: check test build fixtures collector-validate smoke clean

check:
	test -z "$$(gofmt -l .)"
	go vet ./...

test:
	go test -race -count=1 ./...

build:
	mkdir -p bin
	go build -trimpath -o bin/otelcheck ./cmd/otelcheck

fixtures: build
	./bin/otelcheck testdata/valid.ndjson
	! ./bin/otelcheck testdata/invalid-secret.ndjson

collector-validate:
	docker run --rm --read-only --user "$$(id -u):$$(id -g)" --cap-drop=ALL --security-opt=no-new-privileges \
		-v "$(CURDIR)/collector/config.yaml:/etc/otelcol-contrib/config.yaml:ro" \
		otel/opentelemetry-collector-contrib@sha256:799dc6cf12c96192af37b5bdba804da8c10b3bc563b43cb90c3f3c58d9572ad6 \
		validate --config=/etc/otelcol-contrib/config.yaml

smoke:
	docker compose up -d --wait
	trap 'docker compose down --volumes' EXIT; \
	curl --fail --silent --show-error http://127.0.0.1:13133/ >/dev/null; \
	for signal in logs metrics traces; do \
		curl --fail --silent --show-error -H 'Content-Type: application/json' \
			--data-binary @testdata/otlp-$$signal.json http://127.0.0.1:4318/v1/$$signal >/dev/null; \
	done; \
	sleep 2; \
	docker compose logs collector > /tmp/otel-collector-smoke.log; \
	for signal in logs metrics traces; do rg -q "test.signal.*$$signal" /tmp/otel-collector-smoke.log; done; \
	! rg -q 'must-not-survive' /tmp/otel-collector-smoke.log

clean:
	rm -f bin/otelcheck
