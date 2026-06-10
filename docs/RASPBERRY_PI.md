# Raspberry Pi Deployment

Callerz runs on **Pi 4/5 (2GB+)** and **Pi Zero 2 W** (audio/chat only, no video encoding).

## ARM build

Docker images build natively on ARM64 (Pi OS 64-bit):

```bash
git clone https://github.com/YOUR_USER/callerz.git
cd callerz
cp .env.example .env
cd frontend && npm install && npm run build && cd ..
docker compose up -d
```

## Resource limits

Add to `docker-compose.yml` under `callerz`:

```yaml
deploy:
  resources:
    limits:
      memory: 384M
```

Recommended Pi settings in `.env`:

```env
CALLERZ_MAX_ROOM_PARTICIPANTS=10
CALLERZ_MAX_UPLOAD_MB=10
```

## Performance tips

1. **Use P2P only** — disable SFU; max 4 video participants on Pi
2. **SD card wear** — mount `/app/data` on USB SSD
3. **Swap** — 512MB swap file if 2GB RAM
4. **Cooling** — sustained WebSocket load heats Pi; use a fan

```bash
# USB SSD mount example
sudo mkdir /mnt/callerz-data
# add to /etc/fstab, then:
docker compose down
# point volume to /mnt/callerz-data
```

## Tailscale (recommended for Pi)

Avoid port forwarding on home router:

```bash
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up
```

Access via `https://pi-hostname.tailnet-name.ts.net` with Tailscale Serve or Caddy on `:443`.

## Expected load

| Pi model | Max concurrent users | Video |
|----------|---------------------|-------|
| Pi 5 4GB | 20–30 | 4-way P2P OK |
| Pi 4 2GB | 10–15 | 2-way OK |
| Pi Zero 2 W | 5–8 | Chat/audio only |

Signaling + chat is lightweight (~50MB RAM). Video is client-side P2P — Pi doesn't transcode.
