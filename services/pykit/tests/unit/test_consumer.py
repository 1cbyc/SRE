import pytest

from examples.catalog import catalog_router
from pykit.app import create_app
from pykit.auth import Principal
from tests.unit.test_app import StubDatabase, client_for, settings


class CatalogAuthenticator:
    async def authenticate(self, token: str) -> Principal | None:
        if token == "catalog-token":
            return Principal(subject="customer-42", scopes=frozenset({"items:write"}))
        return None


@pytest.mark.asyncio
async def test_catalog_consumer_success_and_boundary_failure() -> None:
    app = create_app(settings(), StubDatabase())
    app.include_router(catalog_router(CatalogAuthenticator()))

    async with client_for(app) as client:
        created = await client.post(
            "/items",
            headers={"Authorization": "Bearer catalog-token", "X-Request-ID": "consumer-1"},
            json={"name": "Keyboard"},
        )
        invalid = await client.post(
            "/items",
            headers={"Authorization": "Bearer catalog-token", "X-Request-ID": "consumer-2"},
            json={"name": ""},
        )

    assert created.status_code == 201
    assert created.json() == {"id": "item-001", "name": "Keyboard", "owner": "customer-42"}
    assert invalid.status_code == 422
    assert invalid.json() == {
        "error": {
            "code": "invalid_request",
            "message": "The request did not pass validation.",
            "request_id": "consumer-2",
            "fields": [
                {
                    "location": ["body", "name"],
                    "message": "String should have at least 1 character",
                    "type": "string_too_short",
                }
            ],
        }
    }
