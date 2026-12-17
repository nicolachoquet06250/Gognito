#!/usr/bin/env bash
# Charge locale légère : connexions + refresh en parallèle, latences.
# Usage : bash examples/charge.sh [base] [clientId] [email] [motdepasse] [n]
# Pensez à COGNITO_LOCAL_RATE_LIMIT=0 pour ne pas mesurer la limite de débit.
set -euo pipefail
BASE="${1:-http://localhost:9229}"
CLIENT="${2:-}"
EMAIL="${3:-nicolas@exemple.fr}"
PASS="${4:-Owner!2026}"
N="${5:-50}"
if [ -z "$CLIENT" ]; then echo "clientId requis (2e argument)"; exit 1; fi
appel() {
  local op="$1" corps="$2"
  curl -s -o /dev/null -w '%{time_total}\n' -X POST "$BASE/" \
    -H 'Content-Type: application/x-amz-json-1.1' \
    -H "X-Amz-Target: AWSCognitoIdentityProviderService.$op" -d "$corps"
}
export BASE CLIENT EMAIL PASS
export -f appel
echo "== $N connexions en parallèle (secondes par requête) =="
seq 1 "$N" | xargs -P 10 -I{} bash -c \
  'appel InitiateAuth "{\"ClientId\":\"$CLIENT\",\"AuthFlow\":\"USER_PASSWORD_AUTH\",\"AuthParameters\":{\"USERNAME\":\"$EMAIL\",\"PASSWORD\":\"$PASS\"}}"' \
  | sort -n | awk '{a[NR]=$1; s+=$1} END {printf "n=%d min=%.3f médiane=%.3f p95=%.3f max=%.3f moyenne=%.3f\n", NR, a[1], a[int(NR/2)+1], a[int(NR*0.95)+1], a[NR], s/NR}'
