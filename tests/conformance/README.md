# Tests de conformité externes — Gognito (phase 5)

Quatre bibliothèques clientes réelles, non modifiées, parlent à un
Gognito lancé en local. Objectif (SPEC-11) : prouver la fidélité du
protocole vu de l'extérieur, pas seulement par les tests Go internes.

## Lancement commun

Depuis la racine du dépôt, builder puis lancer le binaire avec le seed
d'exemple et les codes dev (nécessaires aux suites qui font un
`SignUp`) :

```bash
bash scripts/build.sh
COGNITO_LOCAL_DB=:memory: COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml \
  COGNITO_LOCAL_DEV_CODES=on ./bin/gognito
# API + OIDC : http://127.0.0.1:9229
```

Puis chaque suite (détail dans son `README.md`) :

```bash
(cd tests/conformance/jose          && npm install && node index.mjs)
(cd tests/conformance/openid-client && npm install && node index.mjs)
(cd tests/conformance/amplify       && npm install && node index.mjs)
(cd tests/conformance/awssdk        && go mod tidy && go run .)
```

Toutes les suites acceptent `GOGNITO_ENDPOINT` (défaut
`http://127.0.0.1:9229` ; utiliser le même hôte que l'`issuer` du
discovery, `127.0.0.1` par défaut, pas `localhost`). Les suites
`amplify` et `awssdk` créent leur propre pool/client/utilisateur
(suffixe unique) : rejouables sans reset. `jose` et `openid-client`
utilisent le pool/client/compte du seed d'exemple, lus dans le fichier
seed (aucun identifiant en dur).

## Résultats (2026-12-17, Gognito 0.6.0, Node 24.22.1, Go 1.27.5)

| Suite | Bibliothèque | Parcours prouvé | Résultat |
|---|---|---|---|
| [`jose/`](jose/README.md) | jose 6.3.1 | login réel (`SECRET_HASH`), `createRemoteJWKSet` + `jwtVerify` ID/access, rejet token altéré et mauvaise audience | ✅ |
| [`openid-client/`](openid-client/README.md) | openid-client 6.9.1 | discovery, authorization code + PKCE S256 via login hébergé suivi en HTTP (cookies), échange code, userInfo | ✅ |
| [`awssdk/`](awssdk/README.md) | aws-sdk-go-v2 v1.51.0 / cognitoidentityprovider v1.82.1 | pool/client, SignUp/ConfirmSignUp (code `/_dev/codes`), InitiateAuth, GetUser, groupes admin — endpoint seul changé | ✅ |
| [`amplify/`](amplify/README.md) | aws-amplify 6.22.3 | signUp/confirm, signIn **SRP**, fetchAuthSession, MFA TOTP complet (enrôlement + challenge) | ✅ |

## Écarts de fidélité constatés (pour SPEC-11)

1. **Suffixes d'ID de pool non alphanumériques — cassait SRP/Amplify
   (corrigé en 0.6.0).**
   Gognito génère des suffixes pouvant contenir `_` et `-`
   (ex. `eu-west-3_7fA-9G_2`) ; AWS n'émet que de l'alphanumérique.
   Amplify (et les SDK SRP en général) extrait le nom de pool par
   `userPoolId.split('_')[1]` : avec un second `_`, l'identité SRP
   cliente diffère de celle du serveur et `signIn` échoue en
   `NotAuthorizedException: Incorrect username or password.` au
   challenge `PASSWORD_VERIFIER`, mot de passe correct. Reproduit puis
   isolé : suffixe sans `_` → tout passe (le `-` seul est sans effet).
   **Corrigé en phase 5** : identifiants générés en alphabet
   alphanumérique (pool, client, secret), test de régression
   `TestIdentifiantsAlphanumeriques`, suite Amplify relancée sans
   contournement.
2. **Discovery : `grant_types_supported` contenait `"implicit"`**
   (pas un `grant_type` OIDC) — retiré en phase 5.
3. **Issuer en `127.0.0.1`** par défaut (hôte d'écoute) alors que la
   documentation parle de `localhost:9229` : un client OIDC strict
   rejette un issuer différent de celui demandé. Comportement correct
   en soi, mais les exemples doivent utiliser un hôte cohérent (ou
   `COGNITO_LOCAL_ENDPOINT`).
4. Conforme, à ne pas « corriger » : l'access token n'a pas d'`aud`
   mais un `client_id` (comme Cognito) ; Amplify avertit sur
   l'endpoint custom (`userPoolEndpoint`), c'est son comportement
   normal hors AWS.

## Notes

- `node_modules/` est ignoré (`.gitignore` local, en plus de celui de
  la racine) ; `package-lock.json` et `go.sum` sont conservés pour la
  reproductibilité.
- Aucune suite ne modifie le serveur : ce sont des clients externes,
  lancés contre le binaire construit par `scripts/build.sh`.
