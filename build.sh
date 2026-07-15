#!/usr/bin/env bash
# Build binary production (Go)
set -e
cd "$(dirname "$0")"

echo ">> Build mitra-bengkel (production)..."
CGO_ENABLED=0 go build -ldflags="-s -w" -o mitra-bengkel .

echo ">> Selesai. Binary: ./mitra-bengkel"
