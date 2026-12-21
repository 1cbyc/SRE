import os

import pytest

from pykit.config import Settings
from pykit.database import Database

DATABASE_URL = os.getenv("PYKIT_TEST_DATABASE_URL")
pytestmark = pytest.mark.skipif(DATABASE_URL is None, reason="PYKIT_TEST_DATABASE_URL is not set")


@pytest.mark.integration
@pytest.mark.asyncio
async def test_real_postgres_readiness() -> None:
    assert DATABASE_URL is not None
    database = Database(Settings(database_url=DATABASE_URL, environment="test"))
    await database.connect()
    try:
        assert await database.ready()
    finally:
        await database.close()
