# WebRTC Signaling & TURN Setup

## Signaling flow (P2P mesh)

```mermaid
sequenceDiagram
    participant A as Client A
    participant S as Callerz Server
    participant B as Client B

    A->>S: WS connect /ws?room=x&token=jwt
    B->>S: WS connect
    S->>A: presence.list [B]
    S->>B: presence.update [A online]

    A->>A: getUserMedia()
    B->>B: getUserMedia()

    A->>S: webrtc.offer {to: B, sdp}
    S->>B: webrtc.offer {from: A, sdp}
    B->>B: setRemoteDescription + createAnswer
    B->>S: webrtc.answer {to: A, sdp}
    S->>A: webrtc.answer {from: B, sdp}

    A->>S: webrtc.ice {to: B, candidate}
    S->>B: webrtc.ice {from: A, candidate}
    B->>S: webrtc.ice {to: A, candidate}
    S->>A: webrtc.ice {from: B, candidate}

    Note over A,B: Media flows P2P (or via TURN if NAT blocks)
```

## ICE gathering

1. Client calls `POST /api/v1/rooms/{slug}/join` → receives `ice_config`
2. `RTCPeerConnection` uses STUN to discover public IP
3. If direct connection fails → TURN relay

## Coturn configuration

`deploy/coturn/turnserver.conf`:

| Setting | Purpose |
|---------|---------|
| `listening-port=3478` | STUN/TURN UDP/TCP |
| `static-auth-secret` | Must match `CALLERZ_TURN_PASSWORD` pattern |
| `external-ip` | Required behind NAT |
| `min-port` / `max-port` | Relay port range — **open in firewall** |

Generate secret:

```bash
openssl rand -hex 32
```

Update both Coturn config and `.env`:

```env
CALLERZ_TURN_URL=turn:yourdomain.com:3478
CALLERZ_TURN_USERNAME=callerz
CALLERZ_TURN_PASSWORD=<same-secret>
```

## Testing TURN

Use [Trickle ICE](https://webrtc.github.io/samples/src/content/peerconnection/trickle-ice/):

- STUN: `stun:yourdomain.com:3478`
- TURN: `turn:yourdomain.com:3478` with credentials

Type should show `relay` candidates if TURN works.

## When P2P fails

~15% of connections need TURN (symmetric NAT, corporate firewalls). Without TURN, those users see black video.

## Scaling WebRTC

| Participants | Mode | Server bandwidth |
|--------------|------|------------------|
| 2–4 | Mesh P2P | ~0 (signaling only) |
| 5–8 | P2P + simulcast | ~0 |
| 9+ | LiveKit SFU | N × stream bitrate |

Add LiveKit when rooms regularly exceed 6 video participants:

```yaml
# docker-compose optional service
livekit:
  image: livekit/livekit-server:latest
  command: --config /etc/livekit.yaml
```

## Bandwidth optimization

- Cap resolution: `width: 640, height: 360, frameRate: 15`
- Opus `maxaveragebitrate=24000`
- Pause video when tab hidden (`document.visibilityState`)
- Audio-only mode toggle in UI

## Screen sharing

Uses separate `getDisplayMedia()` track. Replace video track on all peer connections when sharing starts.

## Local recording (optional)

Client-side only (no server cost):

```javascript
const recorder = new MediaRecorder(localStream);
recorder.ondataavailable = (e) => chunks.push(e.data);
recorder.start();
// Save blob on stop — never hits server unless uploaded
```
