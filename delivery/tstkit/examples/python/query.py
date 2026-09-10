from __future__ import annotations

import os

import psycopg


def main() -> None:
    database_url = os.environ.get("TSTKIT_DATABASE_URL")
    if database_url is None:
        raise RuntimeError("TSTKIT_DATABASE_URL is required")
    with psycopg.connect(database_url, connect_timeout=5) as connection:
        value = connection.execute("select 42").fetchone()
    if value != (42,):
        raise RuntimeError(f"unexpected query result: {value!r}")
    print("python: PostgreSQL query passed")


if __name__ == "__main__":
    main()
