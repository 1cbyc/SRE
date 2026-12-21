import re
from dataclasses import dataclass
from typing import Protocol

from fastapi import Request

from pykit.errors import ApiError

BEARER_TOKEN_PATTERN = re.compile(r"^[A-Za-z0-9._~+/=-]{1,4096}$")


@dataclass(frozen=True, slots=True)
class Principal:
    subject: str
    scopes: frozenset[str]


class Authenticator(Protocol):
    async def authenticate(self, token: str) -> Principal | None: ...


class RequirePrincipal:
    def __init__(
        self, authenticator: Authenticator, *, scopes: frozenset[str] = frozenset()
    ) -> None:
        self._authenticator = authenticator
        self._scopes = scopes

    async def __call__(self, request: Request) -> Principal:
        values = request.headers.getlist("Authorization")
        if len(values) != 1:
            raise self._unauthorized("A single bearer credential is required.")
        scheme, separator, token = values[0].partition(" ")
        if (
            separator != " "
            or scheme.lower() != "bearer"
            or not BEARER_TOKEN_PATTERN.fullmatch(token)
        ):
            raise self._unauthorized("A valid bearer credential is required.")

        principal = await self._authenticator.authenticate(token)
        if principal is None:
            raise self._unauthorized("The bearer credential was rejected.")
        missing = self._scopes.difference(principal.scopes)
        if missing:
            raise ApiError(
                status_code=403,
                code="insufficient_scope",
                message="The credential does not grant the required scope.",
            )
        return principal

    @staticmethod
    def _unauthorized(message: str) -> ApiError:
        return ApiError(
            status_code=401,
            code="unauthorized",
            message=message,
            headers={"WWW-Authenticate": "Bearer"},
        )
