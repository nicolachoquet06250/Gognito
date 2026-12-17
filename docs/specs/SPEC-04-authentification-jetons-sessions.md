# SPEC-04 — Authentification, jetons JWT, sessions, révocation

- **Statut** : Phase 1 implémentée (SRP/admin en phase 2)
- **Phases** : 1 (mot de passe, refresh), 2 (SRP, admin auth)

## 1. Flux

```mermaid
flowchart TD
    A[InitiateAuth] --> B{AuthFlow}
    B -->|USER_PASSWORD_AUTH| C{Identifiants valides ?}
    B -->|REFRESH_TOKEN_AUTH| D{Refresh token valide<br/>et non révoqué ?}
    B -->|USER_SRP_AUTH - phase 2| E[Challenge PASSWORD_VERIFIER]
    C -->|non| F[NotAuthorizedException]
    C -->|oui, MFA requis| G[Challenge SOFTWARE_TOKEN_MFA<br/>+ Session opaque]
    C -->|oui, mot de passe temporaire| H[Challenge NEW_PASSWORD_REQUIRED]
    C -->|oui| I[AuthenticationResult]
    G -->|RespondToAuthChallenge OK| I
    H -->|RespondToAuthChallenge OK| I
    D -->|oui| I
    D -->|non| F
    I --> J[IdToken + AccessToken JWT RS256<br/>+ RefreshToken opaque]
```

## 2. Exigences — authentification

- **EX-04-1** — `InitiateAuth` / `USER_PASSWORD_AUTH` : vérifie
  identifiants, état du compte (confirmé, activé), `SecretHash` si
  applicable, puis émet les jetons ou un challenge.
- **EX-04-2** — `InitiateAuth` / `REFRESH_TOKEN_AUTH` : échange un
  refresh token valide contre de nouveaux Id/Access tokens ; le refresh
  token n'est pas roté par défaut (comme Cognito), rotation
  configurable par client en phase 3.
- **EX-04-3** — Phase 2 : `USER_SRP_AUTH` (challenge
  `PASSWORD_VERIFIER`, compatibilité Amplify), `AdminInitiateAuth` /
  `AdminRespondToAuthChallenge`, challenge `NEW_PASSWORD_REQUIRED`
  (utilisateurs créés par un admin, SPEC-07).
- **EX-04-4** — Sessions de challenge : jeton opaque, durée de vie
  courte (défaut 3 minutes, configurable), lié à l'utilisateur, au
  client et au challenge attendu ; réutilisation ou session expirée →
  erreur documentée par test.
- **EX-04-5** — Échecs de connexion répétés : limitation locale
  configurable (`TooManyRequestsException` / `LimitExceededException`),
  désactivable pour les tests (SPEC-10).

## 3. Exigences — jetons

- **EX-04-6** — Id token et access token sont des **JWT signés RS256**
  par la clé du pool, avec `kid` ; JWKS publié à
  `GET /{userPoolId}/.well-known/jwks.json` et émetteur
  `iss = {endpoint}/{userPoolId}` (en local, l'endpoint configuré ;
  voir ADR-0004 pour la compatibilité avec un client qui construit
  l'URL AWS).
- **EX-04-7** — Claims de l'id token : `sub`, `aud` (= clientId),
  `iss`, `exp`, `iat`, `auth_time`, `token_use=id`, `cognito:username`,
  attributs utilisateur (`email`, `name`, `email_verified`…),
  `cognito:groups` si l'utilisateur a des groupes.
- **EX-04-8** — Claims de l'access token : `sub`, `client_id`, `iss`,
  `exp`, `iat`, `token_use=access`, `scope` (`aws.cognito.signin.user.admin`
  par défaut), `cognito:groups`, `username`.
- **EX-04-9** — Durées par défaut comme Cognito : id/access 60 minutes,
  refresh 30 jours ; configurables par client (SPEC-02).
- **EX-04-10** — Refresh token opaque, stocké **haché** côté serveur,
  lié à l'utilisateur et au client, révocable individuellement.
- **EX-04-11** — `GlobalSignOut` (jeton d'accès) révoque tous les
  refresh tokens de l'utilisateur ; `RevokeToken` révoque un refresh
  token donné ; `AdminUserGlobalSignOut` en phase 2. Les JWT déjà émis
  restent valides jusqu'à expiration, comme le vrai Cognito — ce
  comportement est documenté, pas « corrigé ».
- **EX-04-12** — Les opérations à jeton d'accès (`GetUser`,
  `ChangePassword`, `DeleteUser`, MFA…) valident signature, expiration,
  `token_use=access` et appartenance au pool ; jeton invalide →
  `NotAuthorizedException`.

## 4. Critères d'acceptation

- Un client vérifie l'id token via le JWKS local (bibliothèque `jose`
  côté application cliente) sans code spécifique au clone.
- Après `GlobalSignOut`, `REFRESH_TOKEN_AUTH` échoue ; avant, il réussit.
- Un utilisateur des groupes `super-admin` reçoit le claim
  `cognito:groups` dans les deux jetons.
