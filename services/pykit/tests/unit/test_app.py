from collections.abc import AsyncIterator
from contextlib import asynccontextmanager

import pytest
from fastapi import FastAPI
from httpx import ASGITransport, AsyncClient

from pykit.app import create_app
from pykit.config import Settings
from pykit.errors import ApiError


class StubDatabase:
    def __init__(self, ready: bool = True) -> None:
        self.is_ready = ready
        self.connected = False

    async def connect(self) -> None:
        self.connected = True

    async def close(self) -> None:
        self.connected = False

    async def ready(self) -> bool:
        return self.is_ready


@asynccontextmanager
async def client_for(app: FastAPI, *, raise_exceptions: bool = True) -> AsyncIterator[AsyncClient]:
    async with app.router.lifespan_context(app):
        transport = ASGITransport(app=app, raise_app_exceptions=raise_exceptions)
        async with AsyncClient(transport=transport, base_url="http://test") as client:
            yield client


def settings() -> Settings:
    return Settings(database_url="postgresql://unused/test", environment="test")


@pytest.mark.asyncio
async def test_liveness_returns_request_id() -> None:
    app = create_app(settings(), StubDatabase())
    async with client_for(app) as client:
        response = await client.get("/health/live", headers={"X-Request-ID": "test-123"})
    assert response.status_code == 200
    assert response.headers["X-Request-ID"] == "test-123"
    assert response.json() == {"status": "ok"}


@pytest.mark.asyncio
async def test_invalid_request_id_is_replaced() -> None:
    app = create_app(settings(), StubDatabase())
    async with client_for(app) as client:
        response = await client.get("/health/live", headers={"X-Request-ID": "contains space"})
    assert response.headers["X-Request-ID"] != "contains space"
    assert len(response.headers["X-Request-ID"]) == 36


@pytest.mark.asyncio
async def test_readiness_fails_when_database_is_unavailable() -> None:
    app = create_app(settings(), StubDatabase(ready=False))
    async with client_for(app) as client:
        response = await client.get("/health/ready")
    assert response.status_code == 503
    assert response.json() == {"status": "unavailable"}


@pytest.mark.asyncio
async def test_resources_are_closed_after_lifespan() -> None:
    database = StubDatabase()
    app = create_app(settings(), database)
    async with client_for(app):
        assert database.connected
    assert not database.connected


@pytest.mark.asyncio
async def test_api_error_has_stable_envelope() -> None:
    app = create_app(settings(), StubDatabase())

    @app.get("/missing")
    async def missing() -> None:
        raise ApiError(status_code=404, code="not_found", message="The resource was not found.")

    async with client_for(app) as client:
        response = await client.get("/missing", headers={"X-Request-ID": "error-test"})
    assert response.status_code == 404
    assert response.json() == {
        "error": {
            "code": "not_found",
            "message": "The resource was not found.",
            "request_id": "error-test",
        }
    }


@pytest.mark.asyncio
async def test_unexpected_error_does_not_expose_details() -> None:
    app = create_app(settings(), StubDatabase())

    @app.get("/failure")
    async def failure() -> None:
        raise RuntimeError("sensitive implementation detail")

    async with client_for(app, raise_exceptions=False) as client:
        response = await client.get("/failure", headers={"X-Request-ID": "failure-test"})
    assert response.status_code == 500
    assert response.json() == {
        "error": {
            "code": "internal_error",
            "message": "The server could not complete the request.",
            "request_id": "failure-test",
        }
    }


@pytest.mark.asyncio
async def test_framework_http_error_has_stable_envelope() -> None:
    app = create_app(settings(), StubDatabase())
    async with client_for(app) as client:
        response = await client.get("/does-not-exist", headers={"X-Request-ID": "missing-route"})
    assert response.status_code == 404
    assert response.json() == {
        "error": {
            "code": "http_error",
            "message": "Not Found",
            "request_id": "missing-route",
        }
    }
