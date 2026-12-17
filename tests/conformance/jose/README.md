# Conformité jose — vérification JWT via JWKS distant

Bibliothèque : **jose 6.3.1** (Node 24). Prouve qu'un vérificateur JWT
standard valide les tokens Gognito sans code spécifique.

## Prérequis

Gognito lancé avec le seed d'exemple, depuis la racine du dépôt :

```bash
bash scripts/build.sh
COGNITO_LOCAL_DB=:memory: COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml ./bin/gognito
```

## Lancement

```bash
cd tests/conformance/jose
npm install
node index.mjs        # ou : npm test
```

Variables optionnelles : `GOGNITO_ENDPOINT` (défaut
`http://127.0.0.1:9229` — utiliser le même hôte que l'`issuer` du
discovery), `GOGNITO_SEED`, `GOGNITO_USERNAME` (défaut
`marie@exemple.fr`, compte seed sans MFA ; pool/client/secret/mot de
passe lus dans le seed, rien en dur).

## Ce qui est vérifié

1. `InitiateAuth` `USER_PASSWORD_AUTH` réel avec `SECRET_HASH`
   (client du seed avec secret, comme AWS).
2. Discovery OIDC du pool → `issuer` + `jwks_uri`.
3. `createRemoteJWKSet` + `jwtVerify` : ID token (issuer + audience =
   client id, `token_use=id`, email, sub), access token (issuer,
   `token_use=access`, `client_id` sans `aud` — comme Cognito).
4. Token au payload altéré → rejet
   (`ERR_JWS_SIGNATURE_VERIFICATION_FAILED`).
5. Audience incorrecte → rejet.

## Résultat

✅ Succès le 2026-12-17 contre Gognito 0.5.0 (binaire `scripts/build.sh`,
base `:memory:`, seed d'exemple). Aucun écart constaté sur cette suite.
