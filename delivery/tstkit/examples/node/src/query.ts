import process from "node:process";

import pg from "pg";

const databaseUrl = process.env.TSTKIT_DATABASE_URL;
if (databaseUrl === undefined) {
  throw new Error("TSTKIT_DATABASE_URL is required");
}

const client = new pg.Client({ connectionString: databaseUrl, connectionTimeoutMillis: 5_000 });
await client.connect();
try {
  const result = await client.query<{ value: number }>("select 42 as value");
  if (result.rows.length !== 1 || result.rows[0]?.value !== 42) {
    throw new Error("unexpected query result");
  }
} finally {
  await client.end();
}
console.log("node: PostgreSQL query passed");
