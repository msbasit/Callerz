# Callerz Architecture

## Design philosophy

**Small, fast, simple, hackable.** Monolith-first with clear internal modules. One binary, one process, SQLite on disk. Upgrade paths exist but are never required for small deployments.

```
┌─────────────────────────────────────────────────────────────┐
│                        Browser (PWA)                        │
│  SvelteKit · WebRTC · WebSocket · IndexedDB (future)        │
└───────────────┬─────────────────────────┬───────────────────┘
                │ HTTPS/WSS               │ UDP (WebRTC media)
                ▼                         ▼
┌───────────────────────────┐   ┌─────────────────────────────┐
│  Caddy / Cloudflare Tunnel│   │  Coturn (TURN/STUN)         │
│  TLS termination          │   │  NAT relay when P2P fails   │
└───────────────┬───────────┘   └─────────────────────────────┘
                │
                ▼
┌─────────────────────────────────────────────────────────────┐
│                    Callerz Go Monolith                      │
│  ┌──────┐ ┌──────────┐ ┌──────┐ ┌───────┐ ┌─────────────┐ │
│  │ Auth │ │ Meetings │ │ Chat │ │ Media │ │ Notifications│ │
│  └──┬───┘ └────┬─────┘ └──┬───┘ └───┬───┘ └──────┬──────┘ │
│     └──────────┴──────────┴─────────┴────────────┘        │
│                         │                                   │
│              ┌──────────┴──────────┐                        │
│              │ SQLite / PostgreSQL │                        │
│              │ Local file storage  │                        │
│              └─────────────────────┘                        │
└─────────────────────────────────────────────────────────────┘
```

## Module breakdown

### 1. Auth (`backend/internal/auth`)

**Folder:** `handlers.go`, `service.go`, `middleware.go`, `tokens.go`

| REST API | Method | Description |
|----------|--------|-------------|
| `/api/v1/auth/register` | POST | Email + password signup |
| `/api/v1/auth/login` | POST | Returns JWT |
| `/api/v1/auth/me` | GET | Current user profile |
| `/api/v1/auth/logout` | POST | Client-side JWT discard |

**Data model:** `users`, `sessions` (optional refresh tokens)

**Security:** bcrypt cost 12, JWT HS256, rate limit on login, CSP headers

**Failure handling:** Generic "invalid credentials" (no user enumeration), lockout after 10 failures / 15 min

---

### 2. Meetings (`backend/internal/meetings`)

| REST API | Method | Description |
|----------|--------|-------------|
| `/api/v1/rooms` | POST | Create room |
| `/api/v1/rooms` | GET | List user's rooms |
| `/api/v1/rooms/{slug}` | GET | Room details |
| `/api/v1/rooms/{slug}/join` | POST | Join via invite token |
| `/api/v1/rooms/{slug}/invite` | POST | Generate invite link |

**WebSocket events:** See [WebSocket protocol](#websocket-protocol)

**Data model:** `rooms`, `room_members`, `invite_tokens`

---

### 3. Chat (`backend/internal/chat`)

Messages persist in SQLite. Real-time delivery via WebSocket hub scoped to room.

| Event | Direction | Payload |
|-------|-----------|---------|
| `chat.message` | client→server | `{ content, reply_to? }` |
| `chat.message` | server→clients | `{ id, user_id, display_name, content, created_at }` |
| `chat.typing` | bidirectional | `{ user_id, is_typing }` |
| `chat.history` | server→client | paginated on join |

**Failure handling:** Optimistic UI with server ack; failed sends retry once

---

### 4. Media / WebRTC (`backend/internal/media`)

Signaling only — media flows peer-to-peer (≤4 participants) or via optional LiveKit SFU (5+).

| Event | Direction | Payload |
|-------|-----------|---------|
| `webrtc.offer` | bidirectional | `{ to, sdp }` |
| `webrtc.answer` | bidirectional | `{ to, sdp }` |
| `webrtc.ice` | bidirectional | `{ to, candidate }` |
| `media.mute` | bidirectional | `{ audio, video }` |
| `media.screen` | bidirectional | `{ active }` |

**ICE config** returned at join: STUN + optional TURN credentials (time-limited)

---

### 5. Notifications (`backend/internal/notifications`)

Lightweight in-app only for MVP. WebSocket push of:

- `presence.update` — online/away/in-call
- `room.invite` — someone joined
- `notification` — generic toast payload

Future: Web Push via VAPID (no paid service)

---

### 6. Storage (`backend/internal/storage`)

| REST API | Method | Description |
|----------|--------|-------------|
| `/api/v1/rooms/{slug}/files` | POST | Multipart upload |
| `/api/v1/rooms/{slug}/files` | GET | List files |
| `/api/v1/files/{id}` | GET | Download (auth + room membership) |

Local filesystem under `CALLERZ_UPLOAD_DIR`. Optional S3 via MinIO.

**Security:** MIME sniffing, size limits, virus scan hook (ClamAV optional), random UUID filenames

---

## WebSocket protocol

Connect: `wss://host/ws?room={slug}&token={jwt}`

All messages: `{ "type": string, "payload": object, "id"?: string }`

### Presence

```json
{ "type": "presence.update", "payload": { "user_id": "...", "status": "online" } }
```

### Heartbeat

Client sends `ping` every 30s; server responds `pong`. Disconnect after 90s silence.

---

## P2P vs SFU decision tree

```
Participants in room?
├── 1–4  → Mesh P2P (default, zero media server)
├── 5–8  → P2P with simulcast + TURN (works on good networks)
└── 9+   → Enable LiveKit CE SFU (optional docker service)
```

**Bandwidth math (mesh):** N participants → each sends (N-1) streams. At 4 people, 3 upstreams × ~500 Kbps ≈ 1.5 Mbps upload. Beyond ~6, SFU saves bandwidth.

---

## Stack tradeoffs

### SvelteKit vs React

| | SvelteKit | React |
|---|-----------|-------|
| Bundle size | ~40% smaller | Larger runtime |
| Memory | Compiles away framework | Virtual DOM overhead |
| Ecosystem | Smaller | Massive |
| **Verdict** | **Choose for Callerz** | Better if team knows React |

### Go vs Node.js

| | Go | Node.js (Fastify) |
|---|----|--------------------|
| Idle RAM | ~15–30 MB | ~80–150 MB |
| Concurrency | Goroutines, great for WS | Event loop, good enough |
| WebRTC libs | Pion (excellent) | mediasoup bindings |
| **Verdict** | **Choose for Callerz** | Fine for JS-only teams |

### SQLite vs PostgreSQL

| | SQLite | PostgreSQL |
|---|--------|------------|
| Ops | Zero | Connection pooling, backups |
| Concurrent writes | One writer | Many |
| Scale | <100 concurrent users | 1000+ |
| **Verdict** | **Default** | When >50 concurrent or HA needed |

---

## Hardest parts to build

1. **WebRTC reliability** — NAT types, TURN costs, reconnect logic
2. **Screen share + camera simultaneously** — browser quirks
3. **Presence at scale** — WebSocket fan-out without Redis (single hub OK for <100)
4. **Mobile Safari** — autoplay policies, background tabs
5. **Recording** — MediaRecorder is client-side only; server recording needs SFU

## Open-source accelerators

| Need | Project |
|------|---------|
| WebRTC SFU | [LiveKit CE](https://github.com/livekit/livekit), [mediasoup](https://mediasoup.org/) |
| Go WebRTC | [Pion](https://github.com/pion/webrtc) |
| TURN | [Coturn](https://github.com/coturn/coturn) |
| Signaling patterns | [PeerJS](https://peerjs.com/) (reference only) |
| Virtualized chat | [svelte-virtual-list](https://github.com/sveltejs/svelte-virtual-list) |
| Local AI (later) | [Whisper.cpp](https://github.com/ggerganov/whisper.cpp), [Ollama](https://ollama.ai/) |

## Bandwidth cost reduction

- Default 360p / 15fps for >3 participants
- Opus audio at 24 kbps
- Disable video for audio-only rooms
- TURN only when ICE fails (~15% of sessions)
- Serve static assets via Cloudflare CDN (free)

## Security checklist

- [x] HTTPS everywhere (Caddy + Let's Encrypt)
- [x] JWT in memory / httpOnly cookie option
- [x] bcrypt passwords
- [x] Rate limiting (token bucket)
- [x] CSP, X-Frame-Options, HSTS
- [x] Room invite tokens (expiring, revocable)
- [x] File upload validation
- [ ] E2E chat (Phase 2 — Signal Protocol or MLS)

## Upgrade path to microservices

Extract in this order when pain appears:

1. **Media SFU** → LiveKit sidecar (already separate process)
2. **File storage** → MinIO / S3
3. **Chat** → if write-heavy, separate with Redis pub/sub
4. **Auth** → if multi-tenant SaaS (you're not building that)

Never extract prematurely.
