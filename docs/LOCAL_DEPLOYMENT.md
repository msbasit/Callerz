# Local Deployment Guide

## Prerequisites

- Docker & Docker Compose
- Node.js 20+ (for frontend build only)
- 2 GB RAM minimum

## One-command startup

```bash
# 1. Configure
cp .env.example .env
# Edit CALLERZ_JWT_SECRET to a random 32+ char string

# 2. Build frontend
cd frontend && npm install && npm run build && cd ..

# 3. Start stack
docker compose up -d

# 4. Open
open http://localhost:8080
```

## Development mode (hot reload)

Terminal 1 — backend:

```bash
cd backend
go run ./cmd/server
```

Terminal 2 — frontend:

```bash
cd frontend
npm install
npm run dev
```

Frontend proxies `/api` and `/ws` to `:8080`.

## Data persistence

SQLite database and uploads live in Docker volume `callerz_data`:

```bash
docker compose exec callerz ls -la /app/data
```

## Production with HTTPS

```bash
# Edit deploy/caddy/Caddyfile with your domain
docker compose --profile production up -d
```

Set `CALLERZ_PUBLIC_URL=https://yourdomain.com` in `.env`.

## Health check

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

## Troubleshooting

| Issue | Fix |
|-------|-----|
| Camera blocked | Use HTTPS or localhost |
| No remote video | Check Coturn, open UDP 3478 |
| 401 on API | Re-login, check JWT secret unchanged |
| Blank page | Run `npm run build` in frontend |
