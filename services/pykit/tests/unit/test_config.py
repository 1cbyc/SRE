import pytest
from pydantic import ValidationError

from pykit.config import Settings


def test_rejects_non_postgres_database_url() -> None:
    with pytest.raises(ValidationError, match="database_url must use"):
        Settings(database_url="sqlite:///tmp/test.db")


def test_rejects_inverted_pool_sizes() -> None:
    with pytest.raises(ValidationError, match="cannot exceed"):
        Settings(
            database_url="postgresql://localhost/test",
            database_pool_min_size=3,
            database_pool_max_size=2,
        )


def test_requires_exporter_endpoint_when_telemetry_is_enabled() -> None:
    with pytest.raises(ValidationError, match="otel_endpoint is required"):
        Settings(database_url="postgresql://localhost/test", otel_enabled=True)
