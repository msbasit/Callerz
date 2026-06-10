# Callerz

A free, self-hosted, lightweight real-time collaboration platform for hobby projects, small communities, and friends.

**Video · Voice · Chat · Screen share · File sharing · Invite links**

Built for Raspberry Pi, spare PCs, and $0 cloud tiers.

## Quick start

```bash
cp .env.example .env
docker compose up -d
```

Open `http://localhost:8080` — register, create a room, share the invite link.

## Stack

| Layer | Choice | Why |
|-------|--------|-----|
| Frontend | SvelteKit + Tailwind | Smallest bundle, lowest client RAM |
| Backend | Go monolith | Single binary, ~20MB RAM idle |
| Database | SQLite → PostgreSQL | Zero ops for MVP |
| Real-time | WebSockets + WebRTC P2P | No media server until needed |
| TURN | Coturn (self-hosted) | NAT traversal, free |
| Proxy | Caddy | Auto HTTPS, one config file |

## Documentation

- [Architecture](docs/ARCHITECTURE.md) — modules, APIs, WebSocket events, tradeoffs
- [Local deployment](docs/LOCAL_DEPLOYMENT.md)
- [Oracle Free Tier](docs/ORACLE_DEPLOYMENT.md)
- [Raspberry Pi](docs/RASPBERRY_PI.md)
- [Tailscale private network](docs/TAILSCALE.md)
- [WebRTC & TURN](docs/WEBRTC.md)
- [Performance](docs/PERFORMANCE.md)
- [Backup](docs/BACKUP.md)

## Project structure

```
callerz/
├── backend/          # Go modular monolith
├── frontend/         # SvelteKit PWA
├── deploy/           # Caddy, Coturn configs
├── docs/             # Guides
└── docker-compose.yml
```

## License

MIT
