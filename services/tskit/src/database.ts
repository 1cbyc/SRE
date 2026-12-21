import { Pool } from "pg";
import type { Config } from "./config.js";

export type Database = Readonly<{
  query: (query: { text: string; query_timeout: number }) => Promise<unknown>;
}>;

export function createPool(config: Config): Pool {
  return new Pool({
    connectionString: config.databaseUrl,
    max: config.databasePoolMax,
    connectionTimeoutMillis: 3_000,
    idleTimeoutMillis: 30_000,
    application_name: config.serviceName,
  });
}

export async function checkDatabase(pool: Database): Promise<void> {
  await pool.query({ text: "SELECT 1", query_timeout: 2_000 });
}
