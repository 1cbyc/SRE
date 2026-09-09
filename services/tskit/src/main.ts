import { buildApp } from "./app.js";
import { loadConfig } from "./config.js";
import { checkDatabase, createPool } from "./database.js";
import { startTelemetry } from "./telemetry.js";

async function main(): Promise<void> {
  const config = loadConfig(process.env);
  const telemetry = startTelemetry(config);
  const pool = createPool(config);
  const app = buildApp(config, pool);
  let stopping = false;
  const stop = async (signal: NodeJS.Signals): Promise<void> => {
    if (stopping) return;
    stopping = true;
    app.log.info({ signal }, "shutdown started");
    const deadline = setTimeout(() => {
      app.log.fatal("shutdown deadline exceeded");
      process.exit(1);
    }, config.shutdownTimeoutMs).unref();
    try {
      await app.close();
      await pool.end();
      await telemetry.shutdown();
      clearTimeout(deadline);
    } catch (error: unknown) {
      app.log.error({ err: error }, "shutdown failed");
      process.exitCode = 1;
    }
  };
  process.once("SIGTERM", () => void stop("SIGTERM"));
  process.once("SIGINT", () => void stop("SIGINT"));
  try {
    await checkDatabase(pool);
    await app.listen({ host: config.host, port: config.port });
  } catch (error: unknown) {
    app.log.fatal({ err: error }, "startup failed");
    await pool.end().catch(() => undefined);
    await telemetry.shutdown().catch(() => undefined);
    process.exitCode = 1;
  }
}

await main();
