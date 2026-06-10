# Backup Strategy

## What to back up

| Data | Location | Priority |
|------|----------|----------|
| SQLite DB | `/app/data/callerz.db` | Critical |
| Uploads | `/app/data/uploads/` | Medium |
| `.env` | Host (not in git) | Critical |
| Coturn secret | `deploy/coturn/` + `.env` | High |

## Docker volume backup

```bash
# Stop writes (optional, SQLite WAL is safe for copy with .db-wal)
docker compose stop callerz

# Backup
docker run --rm \
  -v callerz_callerz_data:/data:ro \
  -v $(pwd)/backups:/backup \
  alpine tar czf /backup/callerz-$(date +%Y%m%d).tar.gz -C /data .

docker compose start callerz
```

## Automated daily backup (cron)

```bash
# /etc/cron.daily/callerz-backup
#!/bin/bash
BACKUP_DIR=/home/ubuntu/backups
mkdir -p "$BACKUP_DIR"
docker run --rm \
  -v callerz_callerz_data:/data:ro \
  -v "$BACKUP_DIR":/backup \
  alpine tar czf "/backup/callerz-$(date +%Y%m%d).tar.gz" -C /data .
find "$BACKUP_DIR" -name 'callerz-*.tar.gz' -mtime +14 -delete
```

## Off-site (free options)

- **Restic + Backblaze B2** — 10 GB free
- **rclone** to Google Drive / S3
- Copy to second machine over Tailscale

```bash
restic -r sftp:user@backup-host:/callerz backup /path/to/backups
```

## Restore

```bash
docker compose down
docker run --rm \
  -v callerz_callerz_data:/data \
  -v $(pwd)/backups:/backup \
  alpine sh -c "cd /data && tar xzf /backup/callerz-20250101.tar.gz"
docker compose up -d
```

## PostgreSQL (if upgraded)

```bash
pg_dump -Fc callerz > callerz.dump
pg_restore -d callerz callerz.dump
```

## Disaster recovery RTO

| Scenario | Recovery time |
|----------|---------------|
| Container crash | Auto-restart (~10s) |
| Volume restore | 5–15 min |
| Full VM rebuild | 30–60 min (Oracle + deploy guide) |

## What NOT to back up

- Docker images (rebuild from Dockerfile)
- `node_modules` / frontend build (rebuild with `npm run build`)
- Ephemeral WebSocket state (clients reconnect)
