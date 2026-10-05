import { randomBytes } from "node:crypto";
import { execFile } from "node:child_process";
import { promisify } from "node:util";

const exec = promisify(execFile);
const suffix = `${process.pid}-${randomBytes(4).toString("hex")}`;
const image = `tskit-smoke:${suffix}`;
const network = `tskit-smoke-${suffix}`;
const postgres = `tskit-postgres-${suffix}`;
const service = `tskit-service-${suffix}`;
const databaseUrl = "postgresql://tskit:smoke-password@postgres:5432/tskit";

async function docker(...args) {
  return exec("docker", args, { maxBuffer: 8 * 1024 * 1024 });
}

async function eventually(check, description) {
  let lastError;
  for (let attempt = 0; attempt < 60; attempt += 1) {
    try {
      return await check();
    } catch (error) {
      lastError = error;
      await new Promise((resolve) => setTimeout(resolve, 500));
    }
  }
  throw new Error(`${description}: ${String(lastError)}`);
}

async function cleanup() {
  await docker("rm", "-f", service, postgres).catch(() => undefined);
  await docker("network", "rm", network).catch(() => undefined);
  await docker("image", "rm", image).catch(() => undefined);
}

try {
  await docker("build", "--tag", image, ".");
  await docker("network", "create", network);
  await docker(
    "run",
    "--detach",
    "--name",
    postgres,
    "--network",
    network,
    "--network-alias",
    "postgres",
    "--env",
    "POSTGRES_DB=tskit",
    "--env",
    "POSTGRES_USER=tskit",
    "--env",
    "POSTGRES_PASSWORD=smoke-password",
    "postgres:17.11-alpine3.23@sha256:9ea644da56f1a82283b173fa38a316636fe7c538991a8ae41998cd3765434991",
  );
  await eventually(
    () =>
      docker(
        "exec",
        postgres,
        "psql",
        "--username=tskit",
        "--dbname=tskit",
        "--tuples-only",
        "--command=SELECT 1",
      ),
    "PostgreSQL did not accept a query",
  );
  await docker(
    "run",
    "--rm",
    "--network",
    network,
    "--read-only",
    "--cap-drop=ALL",
    "--security-opt=no-new-privileges",
    "--env",
    `TSKIT_DATABASE_URL=${databaseUrl}`,
    image,
    "node",
    "dist/migrate.js",
    "up",
  );
  await docker(
    "run",
    "--detach",
    "--name",
    service,
    "--network",
    network,
    "--read-only",
    "--cap-drop=ALL",
    "--security-opt=no-new-privileges",
    "--publish",
    "127.0.0.1::8080",
    "--env",
    `TSKIT_DATABASE_URL=${databaseUrl}`,
    "--env",
    "TSKIT_HOST=0.0.0.0",
    image,
  );
  const portOutput = await eventually(async () => {
    const result = await docker("port", service, "8080/tcp");
    if (result.stdout.trim() === "") throw new Error("port not assigned");
    return result.stdout.trim();
  }, "service port was not assigned");
  const port = portOutput.slice(portOutput.lastIndexOf(":") + 1);
  await eventually(async () => {
    const response = await fetch(`http://127.0.0.1:${port}/health/ready`, {
      signal: AbortSignal.timeout(1_000),
    });
    if (!response.ok) throw new Error(`readiness returned ${response.status}`);
  }, "service did not become ready");
  const { stdout } = await docker("inspect", service);
  const inspection = JSON.parse(stdout)[0];
  const failures = [];
  if (inspection.Config.User !== "10001:10001") failures.push("runtime user");
  if (inspection.HostConfig.ReadonlyRootfs !== true)
    failures.push("read-only root");
  if (!inspection.HostConfig.CapDrop?.includes("ALL"))
    failures.push("dropped capabilities");
  if (!inspection.HostConfig.SecurityOpt?.includes("no-new-privileges"))
    failures.push("no-new-privileges");
  if (failures.length > 0)
    throw new Error(`runtime controls missing: ${failures.join(", ")}`);
  process.stdout.write(
    "image smoke passed: readiness, uid 10001, read-only root, dropped capabilities, no-new-privileges\n",
  );
} finally {
  await cleanup();
}
