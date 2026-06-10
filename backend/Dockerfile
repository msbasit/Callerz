FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /src
COPY backend/go.mod backend/go.sum* ./
RUN go mod download 2>/dev/null || true

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /callerz ./cmd/server

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /callerz /app/callerz

RUN adduser -D -u 1000 callerz && \
    mkdir -p /app/data/uploads && \
    chown -R callerz:callerz /app

USER callerz

ENV CALLERZ_HOST=0.0.0.0
ENV CALLERZ_PORT=8080
ENV CALLERZ_DB_PATH=/app/data/callerz.db
ENV CALLERZ_UPLOAD_DIR=/app/data/uploads

EXPOSE 8080
VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/callerz"]
