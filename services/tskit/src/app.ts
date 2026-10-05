import { randomUUID } from "node:crypto";
import Fastify, {
  type FastifyInstance,
  type FastifyPluginAsync,
} from "fastify";
import { z } from "zod";
import type { Config } from "./config.js";
import { checkDatabase } from "./database.js";
import type { Database } from "./database.js";
import { apiError } from "./errors.js";

const requestIdSchema = z
  .string()
  .min(1)
  .max(128)
  .regex(/^[A-Za-z0-9._:-]+$/);
const echoSchema = z
  .object({ message: z.string().trim().min(1).max(500) })
  .strict();

function requestId(header: string | undefined): string {
  const parsed = requestIdSchema.safeParse(header);
  return parsed.success ? parsed.data : randomUUID();
}

export function buildApp(
  config: Config,
  pool: Database,
  routes?: FastifyPluginAsync,
): FastifyInstance {
  const app = Fastify({
    logger: {
      level: config.logLevel,
      redact: ["req.headers.authorization", "req.headers.cookie"],
    },
    requestIdHeader: false,
    genReqId: (request) =>
      requestId(
        typeof request.headers["x-request-id"] === "string"
          ? request.headers["x-request-id"]
          : undefined,
      ),
    bodyLimit: 1_048_576,
    connectionTimeout: 10_000,
    requestTimeout: 30_000,
  });

  app.addHook("onSend", async (request, reply) => {
    void reply.header("x-request-id", request.id);
  });

  app.get("/health/live", () => ({ status: "ok" }));
  app.get("/health/ready", async (_request, reply) => {
    try {
      await checkDatabase(pool);
      return { status: "ready" };
    } catch (error: unknown) {
      app.log.warn({ err: error }, "readiness check failed");
      return reply.code(503).send({ status: "not_ready" });
    }
  });
  app.post("/v1/echo", async (request, reply) => {
    const parsed = echoSchema.safeParse(request.body);
    if (!parsed.success) {
      const details = parsed.error.issues.map((issue) => ({
        path: issue.path.join("."),
        message: issue.message,
      }));
      return reply
        .code(400)
        .send(
          apiError(
            "invalid_request",
            "Request validation failed",
            request.id,
            details,
          ),
        );
    }
    return reply.code(200).send({ message: parsed.data.message });
  });

  if (routes !== undefined) void app.register(routes, { prefix: "/api" });

  app.setNotFoundHandler(async (request, reply) =>
    reply.code(404).send(apiError("not_found", "Route not found", request.id)),
  );
  app.setErrorHandler(async (error, request, reply) => {
    request.log.error({ err: error }, "request failed");
    if (reply.sent) return;
    await reply
      .code(500)
      .send(apiError("internal_error", "Internal server error", request.id));
  });
  return app;
}
