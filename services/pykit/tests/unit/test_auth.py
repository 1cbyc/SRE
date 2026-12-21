from typing import Annotated

import pytest
from fastapi import Depends

from pykit.app import create_app
from pykit.auth import Principal, RequirePrincipal
from tests.unit.test_app import StubDatabase, client_for, settings


class TokenAuthenticator:
    async def authenticate(self, token: str) -> Principal | None:
        if token == "valid-token":
            return Principal(subject="user-123", scopes=frozenset({"items:read"}))
        return None


@pytest.mark.asyncio
@pytest.mark.parametrize(
    ("authorization", "message"),
    [
        (None, "single bearer credential"),
        ("Basic abc", "valid bearer credential"),
        ("Bearer rejected", "credential was rejected"),
    ],
)
async def test_rejects_missing_malformed_and_invalid_credentials(
    authorization: str | None, message: str
) -> None:
    app = create_app(settings(), StubDatabase())
    requirement = RequirePrincipal(TokenAuthenticator())

    @app.get("/private")
    async def private(principal: Annotated[Principal, Depends(requirement)]) -> str:
        return principal.subject

    headers = {} if authorization is None else {"Authorization": authorization}
    async with client_for(app) as client:
        response = await client.get("/private", headers=headers)
    assert response.status_code == 401
    assert response.headers["WWW-Authenticate"] == "Bearer"
    assert response.json()["error"]["message"].find(message) >= 0


@pytest.mark.asyncio
async def test_enforces_scopes_without_exposing_the_missing_scope() -> None:
    app = create_app(settings(), StubDatabase())
    requirement = RequirePrincipal(TokenAuthenticator(), scopes=frozenset({"items:write"}))

    @app.get("/private")
    async def private(principal: Annotated[Principal, Depends(requirement)]) -> str:
        return principal.subject

    async with client_for(app) as client:
        response = await client.get("/private", headers={"Authorization": "Bearer valid-token"})
    assert response.status_code == 403
    assert response.json()["error"]["code"] == "insufficient_scope"
    assert "items:write" not in response.text
