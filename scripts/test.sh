#!/usr/bin/env bash
# Tests : Go (vet + unitaires), typecheck + tests IHM front, liens docs/planification.
set -euo pipefail
cd "$(dirname "$0")/.."
go vet ./...
go test ./...
# Runner frais (CI/release) : installer les dépendances front si absentes.
if [ ! -d web/node_modules ]; then
  (cd web && npm ci)
fi
(cd web && npm run typecheck && npm test)
python3 scripts/verifier_liens.py
