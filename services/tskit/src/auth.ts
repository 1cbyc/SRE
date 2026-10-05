import type {
  FastifyReply,
  FastifyRequest,
  preHandlerAsyncHookHandler,
} from "fastify";
import { z } from "zod";
import { apiError } from "./errors.js";

const token68 = /^[A-Za-z0-9._~+/-]+={0,}$/;
const principalSchema = z
  .object({
    subject: z.string().trim().min(1).max(256),
    scopes: z.array(z.string().regex(/^[a-z][a-z0-9:._-]{0,127}$/)).max(128),
  })
  .strict();

export type Principal = Readonly<{
  subject: string;
  scopes: readonly string[];
}>;

export type Authenticator = (credential: string) => Promise<unknown>;

declare module "fastify" {
  interface FastifyRequest {
    principal: Principal | null;
  }
}

export function bearerCredential(
  authorizationValues: readonly string[] | undefined,
): string | undefined {
  if (authorizationValues?.length !== 1) return undefined;
  const value = authorizationValues[0];
  if (value === undefined || value.length > 4_096) return undefined;
  const match = /^Bearer ([^\s]+)$/i.exec(value);
  const credential = match?.[1];
  return credential !== undefined && token68.test(credential)
    ? credential
    : undefined;
}

function authorizationValues(request: FastifyRequest): readonly string[] {
  const values: string[] = [];
  for (let index = 0; index < request.raw.rawHeaders.length; index += 2) {
    if (request.raw.rawHeaders[index]?.toLowerCase() === "authorization") {
      const value = request.raw.rawHeaders[index + 1];
      if (value !== undefined) values.push(value);
    }
  }
  if (values.length === 0) {
    const value = request.headers.authorization;
    if (typeof value === "string") values.push(value);
  }
  return values;
}

function unauthorized(request: FastifyRequest, reply: FastifyReply): void {
  void reply
    .header("www-authenticate", "Bearer")
    .code(401)
    .send(apiError("unauthorized", "Authentication required", request.id));
}

export function requireAuthentication(
  authenticator: Authenticator,
  requiredScopes: readonly string[] = [],
): preHandlerAsyncHookHandler {
  const scopes = Object.freeze([...new Set(requiredScopes)]);
  return async (request, reply): Promise<void> => {
    const credential = bearerCredential(authorizationValues(request));
    if (credential === undefined) {
      unauthorized(request, reply);
      return;
    }

    let candidate: unknown;
    try {
      candidate = await authenticator(credential);
    } catch (error: unknown) {
      request.log.warn({ err: error }, "credential verification failed");
      unauthorized(request, reply);
      return;
    }
    const parsed = principalSchema.safeParse(candidate);
    if (!parsed.success) {
      unauthorized(request, reply);
      return;
    }
    const principal = Object.freeze<Principal>({
      subject: parsed.data.subject,
      scopes: Object.freeze([...new Set(parsed.data.scopes)]),
    });
    request.principal = principal;
    if (!scopes.every((scope) => principal.scopes.includes(scope))) {
      void reply
        .code(403)
        .send(apiError("forbidden", "Insufficient permission", request.id));
    }
  };
}

export function authenticatedPrincipal(request: FastifyRequest): Principal {
  if (request.principal === null)
    throw new Error("route is missing its authentication hook");
  return request.principal;
}
