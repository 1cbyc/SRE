import { describe, expect, it } from "vitest";
import { loadConfig } from "../../src/config.js";

const required = {
  TSKIT_DATABASE_URL: "postgresql://user:pass@localhost:5432/tskit",
};

describe("loadConfig", () => {
  it("applies safe defaults", () => {
    expect(loadConfig(required)).toMatchObject({
      host: "127.0.0.1",
      port: 8080,
      otelEnabled: false,
      databasePoolMax: 10,
    });
  });
  it.each([
    [{}, "TSKIT_DATABASE_URL"],
    [{ ...required, TSKIT_PORT: "0" }, "TSKIT_PORT"],
    [{ ...required, TSKIT_OTEL_ENABLED: "yes" }, "TSKIT_OTEL_ENABLED"],
    [{ ...required, TSKIT_DATABASE_URL: "https://example.com" }, "PostgreSQL"],
  ])("rejects invalid environment %o", (environment, expected) => {
    expect(() => loadConfig(environment)).toThrow(expected);
  });
});
