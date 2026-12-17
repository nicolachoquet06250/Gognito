# Conformité openid-client — OIDC authorization code + PKCE

Bibliothèque : **openid-client 6.9.1** (API v6, Node 24). Prouve le
parcours OIDC complet avec une bibliothèque cliente standard, login
hébergé inclus.

## Prérequis

Gognito lancé avec le seed d'exemple (le client OAuth du seed —
callback `http://localhost:3000/callback`, flows `code`/`implicit` —
est compatible tel quel, aucun pool/client supplémentaire) :

```bash
bash scripts/build.sh
COGNITO_LOCAL_DB=:memory: COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml ./bin/gognito
```

## Lancement

```bash
cd tests/conformance/openid-client
npm install
node index.mjs        # ou : npm test
```

Variables optionnelles : `GOGNITO_ENDPOINT` (défaut
`http://127.0.0.1:9229`, même hôte que l'`issuer`), `GOGNITO_SEED`,
`GOGNITO_USERNAME` (défaut `marie@exemple.fr`).

## Ce qui est vérifié

1. `discovery()` sur `/{poolId}` — openid-client valide le document
   (`allowInsecureRequests` car Gognito local est en HTTP, assumé).
2. `buildAuthorizationUrl` avec PKCE S256, `state`, `nonce` ; suivi
   HTTP du login hébergé comme un navigateur :
   `/oauth2/authorize` → 302 `/login` → POST formulaire → cookie de
   session → 302 vers le callback avec `code` + `state`.
3. `authorizationCodeGrant()` : échange du code, validation de l'ID
   token par openid-client (signature JWKS, `iss`, `aud`, `nonce`).
4. `fetchUserInfo()` : `sub` cohérent, email présent.

## Résultat

✅ Succès le 2026-12-17 contre Gognito 0.5.0. Écart mineur relevé :
`grant_types_supported` du discovery contient `"implicit"`, qui n'est
pas un `grant_type` OIDC — openid-client le tolère, mais un client
strict pourrait le signaler (voir `../README.md`).
