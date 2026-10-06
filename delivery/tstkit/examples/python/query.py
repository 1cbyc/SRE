from __future__ import annotations

import os

import psycopg


def main() -> None:
    database_url = os.environ.get("TSTKIT_DATABASE_URL")
    if database_url is None:
        raise RuntimeError("TSTKIT_DATABASE_URL is required")
    with psycopg.connect(database_url, connect_timeout=5) as connection:
        connection.execute(
            "create table job (id bigint primary key, state text not null "
            "check (state in ('pending', 'done')))"
        )
        connection.execute("insert into job (id, state) values (1, 'pending')")
        connection.commit()
        try:
            connection.execute("insert into job (id, state) values (2, 'invalid')")
        except psycopg.errors.CheckViolation:
            connection.rollback()
        else:
            raise RuntimeError("database accepted an invalid state")
        row = connection.execute("select id, state from job").fetchone()
    if row != (1, "pending"):
        raise RuntimeError(f"unexpected persisted row: {row!r}")
    print("python: migration and constraint passed")


if __name__ == "__main__":
    main()
