import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { Client } from "pg";
import { describe, expect, it } from "vitest";
import { migrate } from "../../src/migrate.js";

describe("PostgreSQL migrations", () => {
  it("applies migrations once against a real database", async () => {
    const databaseUrl = process.env["TSKIT_TEST_DATABASE_URL"];
    if (databaseUrl === undefined)
      throw new Error("TSKIT_TEST_DATABASE_URL is required");
    const directory = join(
      dirname(fileURLToPath(import.meta.url)),
      "../../migrations",
    );
    const client = new Client({ connectionString: databaseUrl });
    await client.connect();
    try {
      await client.query(
        "DROP TABLE IF EXISTS service_meta, schema_migrations",
      );
      expect(await migrate(databaseUrl, directory)).toBe(1);
      expect(await migrate(databaseUrl, directory)).toBe(0);
      const result = await client.query<{ name: string }>(
        "SELECT name FROM schema_migrations",
      );
      expect(result.rows).toEqual([{ name: "001_service_meta.sql" }]);
    } finally {
      await client.end();
    }
  });
});
