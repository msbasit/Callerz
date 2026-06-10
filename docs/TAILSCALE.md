# Tailscale Private Deployment

Run Callerz on a home server reachable only to your tailnet — no public exposure.

## Setup

```bash
# On your server
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up
```

Note your MagicDNS name: `server.tailXXXX.ts.net`

## Option A: Tailscale Serve (simplest)

```bash
tailscale serve --bg --https=443 http://127.0.0.1:8080
```

Users on your tailnet open `https://server.tailXXXX.ts.net`

Set in `.env`:

```env
CALLERZ_PUBLIC_URL=https://server.tailXXXX.ts.net
```

## Option B: Docker + Caddy on tailnet only

Bind Callerz to tailnet IP only:

```yaml
# docker-compose override
services:
  callerz:
    ports:
      - "100.64.0.X:8080:8080"  # your Tailscale IP
```

## TURN over Tailscale

For users **only** on the same tailnet, STUN often suffices (direct paths). For mixed (some on tailnet, some public), run Coturn with:

```
external-ip=<tailscale-ip>
```

## ZeroTier alternative

Same pattern — join network, bind to ZeroTier interface IP, share network ID with friends.

## Security benefits

- No ports open on home router
- WireGuard encryption via Tailscale
- ACLs: restrict who reaches Callerz in Tailscale admin console

```json
// Tailscale ACL example
{
  "acls": [
    { "action": "accept", "src": ["group:family"], "dst": ["tag:callerz:*"] }
  ]
}
```

Tag your Callerz server with `tag:callerz`.
