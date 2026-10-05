import type { FastifyPluginAsync } from "fastify";
import {
  authenticatedPrincipal,
  requireAuthentication,
  type Authenticator,
} from "../auth.js";

export function catalogRoutes(
  authenticator: Authenticator,
): FastifyPluginAsync {
  return (app): Promise<void> => {
    app.decorateRequest("principal", null);
    app.get(
      "/v1/catalog",
      { preHandler: requireAuthentication(authenticator, ["catalog:read"]) },
      (request) => ({
        requestedBy: authenticatedPrincipal(request).subject,
        items: [
          { id: "starter", name: "Starter service" },
          { id: "worker", name: "Background worker" },
        ],
      }),
    );
    return Promise.resolve();
  };
}
