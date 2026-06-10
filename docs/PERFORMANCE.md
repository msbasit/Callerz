# Performance Optimization Guide

## Target hardware

| Resource | MVP | Comfortable |
|----------|-----|-------------|
| CPU | 2 cores | 4 cores |
| RAM | 512 MB | 2 GB |
| Disk | 1 GB | 10 GB + uploads |
| Users | 10–30 | 50–100 |

## Backend (Go)

- **Single process** — no Redis until >100 WS connections
- **SQLite WAL** — already enabled in DSN
- **Static compression** — Caddy `encode gzip zstd`
- **Rate limiting** — 120 req/min/IP default

Build optimized binary:

```bash
CGO_ENABLED=0 go build -ldflags="-s -w" -o callerz ./cmd/server
```

Expected idle: **15–30 MB RAM**

## Frontend (SvelteKit)

- Static adapter — no SSR server
- Code-split routes — room page loads WebRTC only when needed
- Virtualize chat when >200 messages (add `svelte-virtual-list`)
- PWA caches shell — repeat visits skip network for assets

Build:

```bash
npm run build
# Output ~200KB gzip initial JS (typical)
```

## WebRTC

| Optimization | Savings |
|--------------|---------|
| 360p @ 15fps default | ~60% vs 720p |
| Opus 24 kbps audio | ~50% vs default |
| P2P mesh ≤4 users | Zero server media bandwidth |
| TURN only on failure | ~85% sessions skip relay |

```javascript
// Adaptive quality example
const sender = pc.getSenders().find(s => s.track?.kind === 'video');
const params = sender.getParameters();
params.encodings[0].maxBitrate = participantCount > 3 ? 300_000 : 800_000;
await sender.setParameters(params);
```

## When to switch P2P → SFU

| Signal | Action |
|--------|--------|
| >4 video participants regularly | Add LiveKit CE |
| Users report high CPU | SFU + single downstream |
| Upload >2 Mbps on client | SFU |
| Recording needed server-side | SFU required |

## Docker image size

Alpine multi-stage build → **~15 MB** image

## Monitoring (free)

- **Uptime:** UptimeRobot free tier → `/health`
- **Logs:** `docker compose logs -f callerz`
- **Metrics:** Prometheus + Grafana (optional compose profile) or Netdata on host

## Load test expectations

Single Oracle Free VM (2 OCPU):

- 500 REST req/s (health endpoint)
- 100 concurrent WebSocket connections
- Chat: 50 msg/s aggregate
- Video: limited by clients (P2P), not server

Bottleneck is usually **TURN bandwidth**, not Callerz API.

## Reconnection

- WS auto-reconnect every 3s (frontend)
- WebRTC ICE restart on `connectionState === 'failed'`
- Chat history replayed on WS reconnect via `chat.history`
