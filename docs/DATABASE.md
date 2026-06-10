# Database Schema

Callerz uses SQLite by default. Schema is applied automatically on startup via `backend/internal/db/db.go`.

## ER diagram

```
users ─────┬───── rooms (owner_id)
           │
           ├───── room_members ───── rooms
           │
           ├───── messages ───────── rooms
           │
           ├───── files ──────────── rooms
           │
           └───── invite_tokens ──── rooms
```

## Tables

### users

| Column | Type | Notes |
|--------|------|-------|
| id | TEXT PK | UUID |
| email | TEXT UNIQUE | Lowercase |
| password_hash | TEXT | bcrypt |
| display_name | TEXT | |
| avatar_url | TEXT | Optional |
| created_at | DATETIME | |
| updated_at | DATETIME | |

### rooms

| Column | Type | Notes |
|--------|------|-------|
| id | TEXT PK | UUID |
| slug | TEXT UNIQUE | 8-char hex invite path |
| name | TEXT | Display name |
| owner_id | TEXT FK → users | |
| is_public | INTEGER | 0/1 |
| max_participants | INTEGER | Default 50 |
| created_at | DATETIME | |
| updated_at | DATETIME | |

### room_members

| Column | Type | Notes |
|--------|------|-------|
| room_id | TEXT FK | CASCADE delete |
| user_id | TEXT FK | |
| role | TEXT | owner, member |
| joined_at | DATETIME | |
| **PK** | (room_id, user_id) | |

### invite_tokens

| Column | Type | Notes |
|--------|------|-------|
| id | TEXT PK | |
| room_id | TEXT FK | |
| token | TEXT UNIQUE | 32-char hex |
| created_by | TEXT FK → users | |
| expires_at | DATETIME | NULL = never |
| max_uses | INTEGER | NULL = unlimited |
| use_count | INTEGER | |
| created_at | DATETIME | |

### messages

| Column | Type | Notes |
|--------|------|-------|
| id | TEXT PK | |
| room_id | TEXT FK | Indexed (room_id, created_at DESC) |
| user_id | TEXT FK | |
| content | TEXT | Max 4000 via WS |
| reply_to | TEXT FK → messages | Optional |
| created_at | DATETIME | |

### files

| Column | Type | Notes |
|--------|------|-------|
| id | TEXT PK | |
| room_id | TEXT FK | |
| user_id | TEXT FK | |
| filename | TEXT | Original name |
| stored_name | TEXT | UUID on disk |
| mime_type | TEXT | Validated allowlist |
| size_bytes | INTEGER | |
| created_at | DATETIME | |

## PostgreSQL migration path

When SQLite write contention appears (>30 concurrent users):

```env
CALLERZ_DATABASE_URL=postgres://callerz:pass@localhost:5432/callerz
```

Schema is compatible — swap driver in `db.Open()` and use `lib/pq` or `pgx`. Enable connection pool (`MaxOpenConns: 25`).

## Indexes

- `idx_rooms_owner` — list rooms by owner
- `idx_invite_token` — fast invite lookup
- `idx_messages_room` — chat history pagination
- `idx_files_room` — file listing

## Cleanup jobs

Run daily via cron or GitHub Action:

```bash
# Delete uploads older than retention (implement via storage.CleanupOld)
curl -X POST http://localhost:8080/admin/cleanup  # future endpoint
```

Or manual:

```sql
DELETE FROM files WHERE created_at < datetime('now', '-30 days');
```
