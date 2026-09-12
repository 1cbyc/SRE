# syntax=docker/dockerfile:1.20
FROM node:24.20.0-alpine3.23@sha256:0388af2af070cd4736a1567cfed02469ba117848845b4165d87a333edb53d2ca
ENV NODE_ENV=production
WORKDIR /app
COPY --chown=10001:10001 package.json server.mjs health.mjs ./
USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=2s --start-period=2s --retries=3 CMD ["node", "/app/health.mjs"]
ENTRYPOINT ["node", "/app/server.mjs"]
