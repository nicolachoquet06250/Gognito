# P1-L4-F02 — JWT RS256, claims Cognito et JWKS

- **Priorité** : Critique
- **Rang global d'implémentation** : n°18/83
- **Phase** : 1 — MVP drop-in · **Lot** : 4 — Authentification et jetons
- **Références** : [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md), [ADR-0004](../../../docs/adr/ADR-0004-jetons-jwt-rs256-jwks.md)
- **Statut** : À faire

## Objectif

Des jetons vérifiables par les clients existants, groupes compris.

## Tâches

- [x] P1-L4-F02-T1 (Critique) — Paire RSA 2048 par pool générée et persistée, kid stable, signature RS256
- [x] P1-L4-F02-T2 (Critique) — Claims id token : sub, aud, iss local, exp, token_use, cognito:username, attributs, cognito:groups
- [x] P1-L4-F02-T3 (Critique) — Claims access token : client_id, scope, token_use=access, cognito:groups
- [x] P1-L4-F02-T4 (Critique) — GET /{userPoolId}/.well-known/jwks.json au même chemin relatif que le vrai service
- [x] P1-L4-F02-T5 (Critique) — Tests de vérification avec une bibliothèque JWT standard (jose côté client de test)
- [x] P1-L4-F02-T6 (Critique) — kid inconnu ou jeton d'un autre pool rejetés proprement par les opérations à jeton

## Critère de fin

Un client vérifie les jetons via le JWKS local sans code spécifique.
