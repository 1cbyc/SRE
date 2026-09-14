from typing import Annotated

from fastapi import APIRouter, Depends
from pydantic import BaseModel, Field

from pykit.auth import Authenticator, Principal, RequirePrincipal


class CreateItem(BaseModel):
    name: str = Field(min_length=1, max_length=80)


class Item(BaseModel):
    id: str
    name: str
    owner: str


def catalog_router(authenticator: Authenticator) -> APIRouter:
    router = APIRouter(prefix="/items", tags=["items"])
    require_writer = RequirePrincipal(authenticator, scopes=frozenset({"items:write"}))

    @router.post("", status_code=201)
    async def create_item(
        command: CreateItem,
        principal: Annotated[Principal, Depends(require_writer)],
    ) -> Item:
        return Item(id="item-001", name=command.name, owner=principal.subject)

    return router
