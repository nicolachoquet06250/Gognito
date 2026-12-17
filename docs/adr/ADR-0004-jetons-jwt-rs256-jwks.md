# ADR-0004 — JWT RS256 par pool, JWKS local, émetteur local

- **Statut** : Décidé (Nicolas, 2026-12-17)
- **Date** : 2026-12-17

## Contexte

Les applications clientes vérifient les jetons Cognito via le JWKS du
pool, avec `iss = https://cognito-idp.<région>.amazonaws.com/<poolId>`
et `aud = clientId`. En local, l'émetteur réel est le clone : il faut
que la vérification fonctionne sans code spécifique, tout en restant
honnête sur l'origine des jetons.

## Décision

- Une paire **RSA 2048 par pool**, générée au premier démarrage et
  persistée (ADR-0003) ; signature **RS256**, `kid` stable.
- JWKS publié à `GET /{userPoolId}/.well-known/jwks.json` — même chemin
  relatif que le vrai service.
- `iss = {endpoint public configuré}/{userPoolId}` (ex.
  `http://localhost:9229/eu-west-3_xxxx`). L'application cliente
  configure son émetteur attendu en local, comme elle configure
  l'endpoint : un seul réglage d'environnement, aucun code spécifique.
- Claims identiques à Cognito (SPEC-04, EX-04-7/8), y compris
  `cognito:groups` et `token_use`.

```mermaid
sequenceDiagram
    participant App as Application cliente
    participant Clone as Clone Cognito (local)
    App->>Clone: InitiateAuth / RespondToAuthChallenge
    Clone-->>App: IdToken + AccessToken (JWT RS256, kid)
    App->>Clone: GET /{poolId}/.well-known/jwks.json
    Clone-->>App: clés publiques du pool
    App->>App: vérifie signature, iss local, aud, exp, token_use
    Note over App: même code qu'en production,<br/>seul l'émetteur configuré change
```

## Alternatives écartées

- **Usurper l'émetteur AWS** (`iss` amazonaws.com) : trompeur et
  dangereux (un jeton local paraîtrait émis par AWS) ; refusé.
- **HS256 avec secret partagé** : incompatible avec la vérification JWKS
  des clients existants.

## Conséquences

- Le client ArduinoBlock doit rendre son URL d'émetteur/JWKS
  configurable par environnement (aujourd'hui construite depuis la
  région) : petit changement côté application, à faire quand la phase 1
  démarre, utile aussi pour d'autres environnements.
- Perdre la base = perdre les clés = jetons invalidés : assumé en local.
