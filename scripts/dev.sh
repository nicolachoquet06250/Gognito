#!/usr/bin/env bash
# Dev : binaire Go (9229) + Vite avec rechargement à chaud (5173, proxy).
set -euo pipefail
cd "$(dirname "$0")/.."
go run ./cmd/gognito &
GO_PID=$!
trap 'kill $GO_PID' EXIT
cd web && npm run dev
