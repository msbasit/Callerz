# Oracle Cloud Free Tier Deployment

Oracle's Always Free tier provides an **Ampere A1** VM (4 OCPU, 24 GB RAM) — more than enough for Callerz.

## 1. Create VM

1. Oracle Cloud Console → Compute → Instances → Create
2. **Shape:** VM.Standard.A1.Flex — 2 OCPU, 4 GB RAM (leave headroom)
3. **Image:** Ubuntu 22.04 aarch64
4. **Networking:** Assign public IP, open ports in Security List:
   - 22 (SSH)
   - 80, 443 (HTTP/S)
   - 3478 UDP/TCP (TURN)
   - 49152–49252 UDP (TURN relay range)

## 2. Install Docker

```bash
ssh ubuntu@YOUR_IP
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
newgrp docker
sudo apt install -y docker-compose-plugin git
```

## 3. Deploy Callerz

```bash
git clone https://github.com/YOUR_USER/callerz.git
cd callerz
cp .env.example .env
```

Edit `.env`:

```env
CALLERZ_PUBLIC_URL=https://meet.yourdomain.com
CALLERZ_JWT_SECRET=<openssl rand -hex 32>
CALLERZ_TURN_URL=turn:meet.yourdomain.com:3478
```

```bash
cd frontend && npm install && npm run build && cd ..
docker compose --profile production up -d
```

## 4. DNS

Point `meet.yourdomain.com` A record to Oracle public IP.

## 5. Coturn external IP

Edit `deploy/coturn/turnserver.conf`:

```
external-ip=YOUR_PUBLIC_IP
```

Restart: `docker compose restart coturn`

## Cost

**$0/month** on Always Free. Egress is 10 TB/month free — video P2P keeps server egress low.

## Alternative: Cloudflare Tunnel (no open ports)

```bash
cloudflared tunnel create callerz
cloudflared tunnel route dns callerz meet.yourdomain.com
```

Point tunnel to `http://localhost:8080`. TURN still needs UDP ports or use a TURN service.
