.PHONY: check test integration migrate build audit image-smoke

check:
	uv run ruff format --check .
	uv run ruff check .
	uv run mypy

test:
	uv run pytest tests/unit

integration:
	uv run pytest -m integration tests/integration

migrate:
	uv run alembic upgrade head

build:
	uv build --no-sources

audit:
	uv export --frozen --no-dev --no-emit-project | uv run pip-audit --cache-dir .cache/pip-audit --requirement /dev/stdin

image-smoke:
	python3 tests/container_smoke.py
