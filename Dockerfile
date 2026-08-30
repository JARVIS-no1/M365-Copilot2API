FROM golang:1.23-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/m365-copilot2api ./cmd/server

FROM alpine:3.20
RUN addgroup -S m365 && adduser -S -G m365 m365 \
    && apk add --no-cache ca-certificates tzdata \
    && mkdir -p /data /app
WORKDIR /app
COPY --from=build /out/m365-copilot2api /app/m365-copilot2api
COPY --from=build /src/web /app/web
COPY scripts/docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh \
    && chown -R m365:m365 /app /data
USER m365
EXPOSE 4141
ENV M365_DATA_DIR=/data \
    M365_CONFIG=/data/accounts.json \
    M365_TOKEN_CACHE=/data/token-cache.json \
    M365_SESSION_CACHE=/data/sessions.json \
    M365_API_KEYS=/data/api-keys.json \
    M365_ADMIN_PASSWORD_FILE=/data/admin-password \
    M365_ADMIN_PASSWORD_BOOTSTRAP_FILE=/run/secrets/m365_admin_password \
    M365_CHAT_TIMEOUT_SECONDS=900 \
    M365_IMAGE_TIMEOUT_SECONDS=150 \
    PGSTORE_TABLE=m365_copilot2api_kv
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${PORT:-4141}/api/version" >/dev/null || exit 1
ENTRYPOINT ["/app/docker-entrypoint.sh"]
