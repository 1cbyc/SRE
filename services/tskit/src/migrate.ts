import { readFile, readdir } from "node:fs/promises";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { Client } from "pg";
import { loadConfig } from "./config.js";

const migrationName = /^\d{3}_[a-z0-9_]+\.sql$/;

export async function migrate(
  databaseUrl: string,
  directory: string,
): Promise<number> {
  const client = new Client({
    connectionString: databaseUrl,
    connectionTimeoutMillis: 3_000,
    application_name: "tskit-migrate",
  });
  await client.connect();
  try {
    await client.query("SELECT pg_advisory_lock(735_544_921)");
    await client.query(
      "CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())",
    );
    const applied = await client.query<{ name: string }>(
      "SELECT name FROM schema_migrations",
    );
    const known = new Set(applied.rows.map((row) => row.name));
    const files = (await readdir(directory))
      .filter((name) => migrationName.test(name))
      .sort();
    let count = 0;
    for (const name of files) {
      if (known.has(name)) continue;
      const sql = await readFile(join(directory, name), "utf8");
      await client.query("BEGIN");
      try {
        await client.query(sql);
        await client.query("INSERT INTO schema_migrations (name) VALUES ($1)", [
          name,
        ]);
        await client.query("COMMIT");
        count += 1;
      } catch (error: unknown) {
        await client.query("ROLLBACK");
        throw error;
      }
    }
    return count;
  } finally {
    await client
      .query("SELECT pg_advisory_unlock(735_544_921)")
      .catch(() => undefined);
    await client.end();
  }
}

if (
  process.argv[1] !== undefined &&
  fileURLToPath(import.meta.url) === process.argv[1]
) {
  const config = loadConfig(process.env);
  const directory = join(
    dirname(fileURLToPath(import.meta.url)),
    "../migrations",
  );
  const count = await migrate(config.databaseUrl, directory);
  process.stdout.write(`applied ${String(count)} migration(s)\n`);
}
