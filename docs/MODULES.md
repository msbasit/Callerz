# Module Reference

Per-module structure, APIs, events, failure handling, and security for Callerz.

---

## Auth

```
backend/internal/auth/
├── service.go      # Register, login, JWT issue/parse
├── handler.go      # REST handlers
```

**APIs:** `POST /api/v1/auth/register|login`, `GET /api/v1/auth/me`

**Security:** bcrypt cost 12, JWT HS256, generic login errors, rate limit via global middleware

**Failures:** DB down → 500; invalid token → 401; duplicate email → 409

---

## Meetings

```
backend/internal/meetings/
├── service.go      # Rooms, members, invites
├── handler.go      # REST handlers
```

**APIs:** CRUD rooms, join, invite tokens

**WebSocket:** Indirect — join triggers WS auth check on `/ws`

**Failures:** Full room → 403; bad invite → 403; slug collision → retried internally

---

## Chat

```
backend/internal/chat/
└── service.go      # Persist + history queries
```

**WebSocket events:**

| Event | Direction |
|-------|-----------|
| `chat.message` | ↔ |
| `chat.typing` | ↔ |
| `chat.history` | → client on connect |

**Failures:** Save fail → logged, no broadcast; oversized message dropped (>4000 chars)

---

## Media (signaling)

```
backend/internal/media/
└── service.go      # ICE config, P2P/SFU recommendation

frontend/src/lib/webrtc/
└── client.ts       # RTCPeerConnection mesh
```

**WebSocket events:** `webrtc.offer`, `webrtc.answer`, `webrtc.ice`, `media.mute`, `media.screen`

**Failures:** ICE fail → client retries; TURN fallback via Coturn config

---

## Notifications

```
backend/internal/notifications/
└── notifications.go   # Toast/join payload builders
```

**Events:** `notification`, `room.invite`, `presence.update`, `presence.list`

**Future:** Web Push VAPID, optional Ollama summaries

---

## Storage

```
backend/internal/storage/
├── service.go      # Save, list, cleanup
├── handler.go      # Upload/download HTTP
```

**APIs:** `POST/GET /api/v1/rooms/{slug}/files`, `GET /api/v1/files/{id}`

**Security:** MIME allowlist, size cap, membership check, random stored names

**Failures:** Disk full → 500; bad type → 400; retention cleanup via `CleanupOld()`

---

## WebSocket Hub

```
backend/internal/ws/
└── hub.go          # Room-scoped fan-out, signaling relay
```

**Connect:** `GET /ws?room={slug}&token={jwt}`

**Failure handling:** 90s ping timeout disconnect; slow client dropped; auto-reconnect on client

---

## Server / Middleware

```
backend/internal/server/server.go    # Chi router, CORS, static SPA
backend/internal/middleware/         # Rate limit, security headers
backend/cmd/server/main.go           # Entrypoint
```

---

## Frontend

```
frontend/src/
├── lib/api.ts           # REST client
├── lib/stores/auth.ts   # JWT persistence
├── lib/ws/socket.ts     # WebSocket client
├── lib/webrtc/client.ts # P2P mesh
└── routes/
    ├── +page.svelte           # Login/register
    ├── dashboard/+page.svelte # Room list
    ├── room/[slug]/+page.svelte  # Call + chat UI
    └── join/[token]/+page.svelte # Invite flow
```

---

## Docker

| File | Purpose |
|------|---------|
| `docker-compose.yml` | callerz + coturn + optional caddy |
| `backend/Dockerfile` | Multi-stage Alpine ~15MB |
| `deploy/caddy/Caddyfile` | HTTPS reverse proxy |
| `deploy/coturn/turnserver.conf` | TURN/STUN |

---

## Example: create room flow

```
1. POST /api/v1/rooms { name: "Family call" }
2. Response { slug: "a1b2c3d4", ... }
3. POST /api/v1/rooms/a1b2c3d4/join → ice_config
4. WS /ws?room=a1b2c3d4&token=...
5. getUserMedia() → webrtc mesh to peers from presence.list
```

See [WEBRTC.md](WEBRTC.md) for signaling sequence diagram.
