import { describe, expect, it } from "vitest";
import { buildApp } from "../../src/app.js";
import type { Config } from "../../src/config.js";
import type { Database } from "../../src/database.js";

const config: Config = {
  host: "127.0.0.1",
  port: 8080,
  logLevel: "silent",
  databaseUrl: "postgresql://unused",
  databasePoolMax: 1,
  shutdownTimeoutMs: 1_000,
  otelEnabled: false,
  otelEndpoint: "http://127.0.0.1:4318",
  serviceName: "tskit",
};

function pool(query: () => Promise<unknown>): Database {
  return { query };
}

describe("HTTP service", () => {
  it("keeps liveness independent of PostgreSQL", async () => {
    const app = buildApp(
      config,
      pool(() => Promise.reject(new Error("down"))),
    );
    const response = await app.inject({ method: "GET", url: "/health/live" });
    expect(response.statusCode).toBe(200);
    expect(response.json()).toEqual({ status: "ok" });
    await app.close();
  });
  it("fails readiness closed", async () => {
    const app = buildApp(
      config,
      pool(() => Promise.reject(new Error("down"))),
    );
    const response = await app.inject({ method: "GET", url: "/health/ready" });
    expect(response.statusCode).toBe(503);
    expect(response.json()).toEqual({ status: "not_ready" });
    await app.close();
  });
  it("preserves a bounded caller request ID", async () => {
    const app = buildApp(
      config,
      pool(() => Promise.resolve({ rows: [] })),
    );
    const response = await app.inject({
      method: "POST",
      url: "/v1/echo",
      headers: { "x-request-id": "req-123" },
      payload: { message: "hello" },
    });
    expect(response.statusCode).toBe(200);
    expect(response.headers["x-request-id"]).toBe("req-123");
    expect(response.json()).toEqual({ message: "hello" });
    await app.close();
  });
  it("replaces an unsafe request ID", async () => {
    const app = buildApp(
      config,
      pool(() => Promise.resolve({ rows: [] })),
    );
    const response = await app.inject({
      method: "GET",
      url: "/health/live",
      headers: { "x-request-id": "unsafe value" },
    });
    expect(response.headers["x-request-id"]).toMatch(/^[0-9a-f-]{36}$/);
    await app.close();
  });
  it("returns stable validation errors", async () => {
    const app = buildApp(
      config,
      pool(() => Promise.resolve({ rows: [] })),
    );
    const response = await app.inject({
      method: "POST",
      url: "/v1/echo",
      payload: { message: "", extra: true },
    });
    expect(response.statusCode).toBe(400);
    expect(response.json()).toMatchObject({
      error: { code: "invalid_request", message: "Request validation failed" },
    });
    await app.close();
  });
  it("returns a stable not-found error", async () => {
    const app = buildApp(
      config,
      pool(() => Promise.resolve({ rows: [] })),
    );
    const response = await app.inject({ method: "GET", url: "/missing" });
    expect(response.statusCode).toBe(404);
    expect(response.json()).toMatchObject({ error: { code: "not_found" } });
    await app.close();
  });
});
