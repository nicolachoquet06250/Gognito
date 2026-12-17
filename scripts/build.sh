#!/usr/bin/env bash
# Build complet : front Vue 3 (web/dist) puis binaire Go qui l'embarque.
set -euo pipefail
cd "$(dirname "$0")/.."
(cd web && npm ci --no-audit --no-fund && npm run build)
mkdir -p bin
go build -ldflags "-X github.com/nicolachoquet06250/Gognito/internal/protocole.Version=$(cat VERSION)" -o bin/gognito ./cmd/gognito
echo "OK : bin/gognito ($(cat VERSION)) — lance-le, IHM sur http://localhost:9229/ui/"
