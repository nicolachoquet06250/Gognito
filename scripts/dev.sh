#!/usr/bin/env bash
# Dev : binaire Go (9229) + Vite avec rechargement à chaud (5173, proxy).
# Le serveur est compilé puis lancé directement : tuer le wrapper
# `go run` laisserait le binaire enfant en vie, port occupé (revue PR #1).
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p bin
go build -o bin/gognito-dev ./cmd/gognito
./bin/gognito-dev &
GO_PID=$!
trap 'kill "$GO_PID" 2>/dev/null || true; wait "$GO_PID" 2>/dev/null || true' EXIT
cd web && npm run dev
