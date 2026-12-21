import { z } from "zod";

const booleanValue = z
  .enum(["true", "false"])
  .default("false")
  .transform((value) => value === "true");

const configSchema = z.object({
  TSKIT_HOST: z.union([z.ipv4(), z.ipv6()]).default("127.0.0.1"),
  TSKIT_PORT: z.coerce.number().int().min(1).max(65_535).default(8080),
  TSKIT_LOG_LEVEL: z
    .enum(["fatal", "error", "warn", "info", "debug", "trace", "silent"])
    .default("info"),
  TSKIT_DATABASE_URL: z
    .url()
    .refine(
      (value) =>
        value.startsWith("postgresql://") || value.startsWith("postgres://"),
      "must be a PostgreSQL URL",
    ),
  TSKIT_DATABASE_POOL_MAX: z.coerce.number().int().min(1).max(100).default(10),
  TSKIT_SHUTDOWN_TIMEOUT_MS: z.coerce
    .number()
    .int()
    .min(100)
    .max(60_000)
    .default(10_000),
  TSKIT_OTEL_ENABLED: booleanValue,
  TSKIT_OTEL_ENDPOINT: z.url().default("http://127.0.0.1:4318"),
  TSKIT_SERVICE_NAME: z
    .string()
    .regex(/^[a-z][a-z0-9._-]{0,62}$/)
    .default("tskit"),
});

export type Config = Readonly<{
  host: string;
  port: number;
  logLevel: z.infer<typeof configSchema>["TSKIT_LOG_LEVEL"];
  databaseUrl: string;
  databasePoolMax: number;
  shutdownTimeoutMs: number;
  otelEnabled: boolean;
  otelEndpoint: string;
  serviceName: string;
}>;

export function loadConfig(environment: NodeJS.ProcessEnv): Config {
  const parsed = configSchema.safeParse(environment);
  if (!parsed.success) {
    throw new Error(`invalid configuration: ${z.prettifyError(parsed.error)}`);
  }
  return {
    host: parsed.data.TSKIT_HOST,
    port: parsed.data.TSKIT_PORT,
    logLevel: parsed.data.TSKIT_LOG_LEVEL,
    databaseUrl: parsed.data.TSKIT_DATABASE_URL,
    databasePoolMax: parsed.data.TSKIT_DATABASE_POOL_MAX,
    shutdownTimeoutMs: parsed.data.TSKIT_SHUTDOWN_TIMEOUT_MS,
    otelEnabled: parsed.data.TSKIT_OTEL_ENABLED,
    otelEndpoint: parsed.data.TSKIT_OTEL_ENDPOINT,
    serviceName: parsed.data.TSKIT_SERVICE_NAME,
  };
}
