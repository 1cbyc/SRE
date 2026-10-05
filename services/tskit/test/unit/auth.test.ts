import { describe, expect, it } from "vitest";
import { bearerCredential } from "../../src/auth.js";
import { buildApp } from "../../src/app.js";
import { catalogRoutes } from "../../src/example/catalog.js";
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
const pool: Database = { query: () => Promise.resolve({ rows: [] }) };

describe("bearer authentication", () => {
  it.each([
    [undefined],
    [[]],
    [["Bearer"]],
    [["Basic abc"]],
    [["Bearer has space"]],
    [["Bearer ok", "Bearer duplicate"]],
    [[`Bearer ${"a".repeat(4_090)}`]],
  ])("rejects an invalid authorization boundary", (values) => {
    expect(bearerCredential(values)).toBeUndefined();
  });

  it("accepts one case-insensitive bearer token", () => {
    expect(bearerCredential(["bearer abc._~+/-=="])).toBe("abc._~+/-==");
  });

  it("rejects missing credentials without invoking the provider", async () => {
    let calls = 0;
    const app = buildApp(
      config,
      pool,
      catalogRoutes(() => {
        calls += 1;
        return Promise.resolve(null);
      }),
    );
    const response = await app.inject({
      method: "GET",
      url: "/api/v1/catalog",
    });
    expect(response.statusCode).toBe(401);
    expect(response.headers["www-authenticate"]).toBe("Bearer");
    expect(response.json()).toMatchObject({ error: { code: "unauthorized" } });
    expect(calls).toBe(0);
    await app.close();
  });

  it("rejects provider errors and invalid principals as unauthorized", async () => {
    for (const provider of [
      () => Promise.reject(new Error("identity provider unavailable")),
      () => Promise.resolve({ subject: "", scopes: ["catalog:read"] }),
    ]) {
      const app = buildApp(config, pool, catalogRoutes(provider));
      const response = await app.inject({
        method: "GET",
        url: "/api/v1/catalog",
        headers: { authorization: "Bearer valid-token" },
      });
      expect(response.statusCode).toBe(401);
      await app.close();
    }
  });

  it("denies a valid principal without disclosing the missing scope", async () => {
    const app = buildApp(
      config,
      pool,
      catalogRoutes(() => Promise.resolve({ subject: "user-1", scopes: [] })),
    );
    const response = await app.inject({
      method: "GET",
      url: "/api/v1/catalog",
      headers: { authorization: "Bearer valid-token" },
    });
    expect(response.statusCode).toBe(403);
    expect(response.body).not.toContain("catalog:read");
    await app.close();
  });

  it("serves the protected consumer and copies provider scope input", async () => {
    const scopes = ["catalog:read"];
    const app = buildApp(
      config,
      pool,
      catalogRoutes(() => Promise.resolve({ subject: "user-1", scopes })),
    );
    const response = await app.inject({
      method: "GET",
      url: "/api/v1/catalog",
      headers: { authorization: "Bearer valid-token" },
    });
    scopes.length = 0;
    expect(response.statusCode).toBe(200);
    expect(response.json()).toMatchObject({ requestedBy: "user-1" });
    await app.close();
  });
});
