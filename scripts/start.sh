#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "==> Building frontend"
cd frontend
npm install
npm run build
cd "$ROOT"

echo "==> Starting Callerz"
docker compose up -d --build

echo "==> Done"
echo "Open http://localhost:8080"
