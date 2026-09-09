FROM golang:1.27.1-alpine3.24 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/service \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.24.1
RUN addgroup -S -g 10001 app && adduser -S -D -H -u 10001 -G app app \
    && apk add --no-cache ca-certificates
COPY --from=build --chown=10001:10001 /out/service /usr/local/bin/service
COPY --from=build --chown=10001:10001 /out/migrate /usr/local/bin/migrate
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/service"]
