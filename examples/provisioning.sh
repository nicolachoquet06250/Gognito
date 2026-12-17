#!/usr/bin/env bash
# Provisioning de bout en bout : crée pool, client, groupe et utilisateur,
# puis se connecte. Avec l'AWS CLI si elle est installée (mêmes commandes
# qu'en production, seul --endpoint-url change), sinon équivalent curl
# au format AWS JSON 1.1.
#
# Usage : bash examples/provisioning.sh [endpoint]
#   endpoint par défaut : http://localhost:9229
set -euo pipefail
ENDPOINT="${1:-http://localhost:9229}"
export AWS_ACCESS_KEY_ID="${AWS_ACCESS_KEY_ID:-local}"
export AWS_SECRET_ACCESS_KEY="${AWS_SECRET_ACCESS_KEY:-local}"
export AWS_DEFAULT_REGION="${AWS_DEFAULT_REGION:-eu-west-3}"

if command -v aws >/dev/null 2>&1; then
  echo "== AWS CLI (--endpoint-url $ENDPOINT) =="
  POOL_ID=$(aws cognito-idp create-user-pool --endpoint-url "$ENDPOINT" \
    --pool-name exemple-app --query 'UserPool.Id' --output text)
  echo "Pool : $POOL_ID"
  CLIENT_ID=$(aws cognito-idp create-user-pool-client --endpoint-url "$ENDPOINT" \
    --user-pool-id "$POOL_ID" --client-name web \
    --explicit-auth-flows ALLOW_USER_PASSWORD_AUTH ALLOW_REFRESH_TOKEN_AUTH ALLOW_USER_SRP_AUTH ALLOW_ADMIN_USER_PASSWORD_AUTH \
    --query 'UserPoolClient.ClientId' --output text)
  echo "Client : $CLIENT_ID"
  aws cognito-idp create-group --endpoint-url "$ENDPOINT" \
    --user-pool-id "$POOL_ID" --group-name admins --precedence 1 >/dev/null
  aws cognito-idp admin-create-user --endpoint-url "$ENDPOINT" \
    --user-pool-id "$POOL_ID" --username admin@exemple.fr \
    --temporary-password 'Temporaire1' --message-action SUPPRESS >/dev/null
  aws cognito-idp admin-add-user-to-group --endpoint-url "$ENDPOINT" \
    --user-pool-id "$POOL_ID" --username admin@exemple.fr --group-name admins
  aws cognito-idp admin-set-user-password --endpoint-url "$ENDPOINT" \
    --user-pool-id "$POOL_ID" --username admin@exemple.fr \
    --password 'Definitif1' --permanent
  aws cognito-idp list-users --endpoint-url "$ENDPOINT" --user-pool-id "$POOL_ID"
  aws cognito-idp admin-initiate-auth --endpoint-url "$ENDPOINT" \
    --user-pool-id "$POOL_ID" --client-id "$CLIENT_ID" \
    --auth-flow ADMIN_USER_PASSWORD_AUTH \
    --auth-parameters USERNAME=admin@exemple.fr,PASSWORD=Definitif1 \
    --query 'AuthenticationResult.TokenType' --output text
else
  echo "== curl (AWS CLI absente) : $ENDPOINT =="
  appel() { # operation corps-json
    curl -s -X POST "$ENDPOINT/" \
      -H 'Content-Type: application/x-amz-json-1.1' \
      -H "X-Amz-Target: AWSCognitoIdentityProviderService.$1" \
      -d "$2"
    echo
  }
  extraire() { python3 -c "import sys,json;print(json.load(sys.stdin)$1)"; }
  POOL_ID=$(appel CreateUserPool '{"PoolName":"exemple-app"}' | extraire "['UserPool']['Id']")
  echo "Pool : $POOL_ID"
  CLIENT_ID=$(appel CreateUserPoolClient "{\"UserPoolId\":\"$POOL_ID\",\"ClientName\":\"web\"}" \
    | extraire "['UserPoolClient']['ClientId']")
  echo "Client : $CLIENT_ID"
  appel CreateGroup "{\"UserPoolId\":\"$POOL_ID\",\"GroupName\":\"admins\",\"Precedence\":1}" >/dev/null
  appel AdminCreateUser "{\"UserPoolId\":\"$POOL_ID\",\"Username\":\"admin@exemple.fr\",\"TemporaryPassword\":\"Temporaire1\",\"MessageAction\":\"SUPPRESS\"}" >/dev/null
  appel AdminAddUserToGroup "{\"UserPoolId\":\"$POOL_ID\",\"Username\":\"admin@exemple.fr\",\"GroupName\":\"admins\"}" >/dev/null
  appel AdminSetUserPassword "{\"UserPoolId\":\"$POOL_ID\",\"Username\":\"admin@exemple.fr\",\"Password\":\"Definitif1\",\"Permanent\":true}" >/dev/null
  echo "Utilisateurs :"
  appel ListUsers "{\"UserPoolId\":\"$POOL_ID\"}"
  echo "Connexion admin (jetons tronqués) :"
  appel AdminInitiateAuth "{\"UserPoolId\":\"$POOL_ID\",\"ClientId\":\"$CLIENT_ID\",\"AuthFlow\":\"ADMIN_USER_PASSWORD_AUTH\",\"AuthParameters\":{\"USERNAME\":\"admin@exemple.fr\",\"PASSWORD\":\"Definitif1\"}}" \
    | python3 -c "import sys,json;r=json.load(sys.stdin)['AuthenticationResult'];print(r['TokenType'], r['IdToken'][:40]+'…')"
fi
echo "OK — provisioning terminé sur $ENDPOINT"
