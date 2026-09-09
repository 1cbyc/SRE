.PHONY: install check test integration build audit image

install:
	npm ci

check:
	npm run check

test:
	npm test

integration:
	npm run integration

build:
	npm run build

audit:
	npm audit --omit=dev --audit-level=high

image:
	docker build -t tskit:local .
