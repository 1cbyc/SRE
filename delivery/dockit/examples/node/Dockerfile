# syntax=docker/dockerfile:1.20
FROM node:24.21.0-alpine3.24@sha256:ebfe2f90462722a7a4de65e91990e97fe0d401c70e0e762c5b53302f905ec1c1
ENV NODE_ENV=production
WORKDIR /app
COPY --chown=10001:10001 package.json server.mjs health.mjs ./
USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=2s --start-period=2s --retries=3 CMD ["node", "/app/health.mjs"]
ENTRYPOINT ["node", "/app/server.mjs"]
