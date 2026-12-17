#!/usr/bin/env bash
# Image Docker multi-étapes (front -> Go -> scratch).
set -euo pipefail
cd "$(dirname "$0")/.."
docker build -t gognito:$(cat VERSION) .
echo "OK : docker run --rm -p 9229:9229 gognito:$(cat VERSION)"
