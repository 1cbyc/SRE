import asyncio
import re
import uuid
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from typing import Protocol

import structlog
from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
from opentelemetry.instrumentation.fastapi import FastAPIInstrumentor
from opentelemetry.sdk.trace import TracerProvider
from starlette.exceptions import HTTPException
from starlette.middleware.base import BaseHTTPMiddleware, RequestResponseEndpoint
from starlette.responses import Response

from pykit.config import Settings
from pykit.database import Database
from pykit.errors import (
    ApiError,
    api_error_handler,
    http_error_handler,
    unexpected_error_handler,
    validation_error_handler,
)
from pykit.logging import configure_logging, request_id_context
from pykit.telemetry import configure_telemetry

REQUEST_ID_PATTERN = re.compile(r"^[A-Za-z0-9._:-]{1,128}$")
logger = structlog.get_logger()


class DatabaseLifecycle(Protocol):
    async def connect(self) -> None: ...

    async def close(self) -> None: ...

    async def ready(self) -> bool: ...


class RequestContextMiddleware(BaseHTTPMiddleware):
    async def dispatch(self, request: Request, call_next: RequestResponseEndpoint) -> Response:
        supplied = request.headers.get("X-Request-ID")
        request_id = (
            supplied if supplied and REQUEST_ID_PATTERN.fullmatch(supplied) else str(uuid.uuid4())
        )
        request.state.request_id = request_id
        token = request_id_context.set(request_id)
        try:
            response = await call_next(request)
            response.headers["X-Request-ID"] = request_id
            return response
        finally:
            request_id_context.reset(token)


def create_app(settings: Settings, database: DatabaseLifecycle | None = None) -> FastAPI:
    configure_logging(settings.log_level)
    db = database or Database(settings)
    telemetry: TracerProvider | None = None

    @asynccontextmanager
    async def lifespan(app: FastAPI) -> AsyncIterator[None]:
        nonlocal telemetry
        await db.connect()
        telemetry = configure_telemetry(settings)
        app.state.database = db
        logger.info(
            "service_started", service=settings.service_name, environment=settings.environment
        )
        try:
            yield
        finally:
            await db.close()
            if telemetry is not None:
                telemetry.shutdown()
            logger.info("service_stopped", service=settings.service_name)

    app = FastAPI(title=settings.service_name, version="0.2.0", lifespan=lifespan)
    app.add_middleware(RequestContextMiddleware)
    app.add_exception_handler(ApiError, api_error_handler)
    app.add_exception_handler(RequestValidationError, validation_error_handler)
    app.add_exception_handler(HTTPException, http_error_handler)
    app.add_exception_handler(Exception, unexpected_error_handler)

    @app.get("/health/live", include_in_schema=False)
    async def liveness() -> dict[str, str]:
        return {"status": "ok"}

    @app.get("/health/ready", include_in_schema=False)
    async def readiness() -> JSONResponse:
        try:
            ready = await asyncio.wait_for(db.ready(), timeout=settings.readiness_timeout_seconds)
        except TimeoutError:
            ready = False
        status = 200 if ready else 503
        return JSONResponse(
            status_code=status, content={"status": "ok" if ready else "unavailable"}
        )

    FastAPIInstrumentor.instrument_app(app)
    return app
