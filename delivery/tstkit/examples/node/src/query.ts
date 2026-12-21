import process from "node:process";

import pg from "pg";

const databaseUrl = process.env.TSTKIT_DATABASE_URL;
if (databaseUrl === undefined) {
  throw new Error("TSTKIT_DATABASE_URL is required");
}

const client = new pg.Client({ connectionString: databaseUrl, connectionTimeoutMillis: 5_000 });
await client.connect();
try {
  await client.query("create table outbox (id bigint primary key, payload jsonb not null)");
  await client.query("begin");
  await client.query("insert into outbox (id, payload) values ($1, $2::jsonb)", [1, JSON.stringify({ kind: "created" })]);
  await client.query("commit");
  const result = await client.query<{ id: string; kind: string }>(
    "select id::text, payload->>'kind' as kind from outbox",
  );
  const row = result.rows[0];
  if (result.rows.length !== 1 || row?.id !== "1" || row.kind !== "created") {
    throw new Error("unexpected committed outbox row");
  }
} finally {
  await client.end();
}
console.log("node: migration and JSON transaction passed");
