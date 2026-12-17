#!/usr/bin/env bash
# Tests : Go (vet + unitaires), typecheck front, liens docs/planification.
set -euo pipefail
cd "$(dirname "$0")/.."
go vet ./...
go test ./...
(cd web && npm run typecheck)
python3 scripts/verifier_liens.py
