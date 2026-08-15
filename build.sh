#!/usr/bin/env bash
set -euo pipefail

echo "Building web assets..."
cd web
pnpm install --frozen-lockfile
pnpm run build
cd ..

echo "Building Go binary..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/pal-manager ./cmd/app

echo "Build completed"
