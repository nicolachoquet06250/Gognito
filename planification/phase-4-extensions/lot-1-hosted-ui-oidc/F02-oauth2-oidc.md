# P4-L1-F02 — OAuth2 authorization code, PKCE, userinfo, logout

- **Priorité** : Moyenne
- **Rang global d'implémentation** : n°70/83
- **Phase** : 4 — Extensions · **Lot** : 1 — Hosted UI et OIDC local
- **Références** : [SPEC-11](../../../docs/specs/SPEC-11-couverture-api-phases.md), [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md)
- **Statut** : À faire

## Objectif

Le protocole OIDC complet sur les mêmes pools et jetons.

## Tâches

- [x] P4-L1-F02-T1 (Moyenne) — Endpoints /oauth2/authorize, /oauth2/token, /oauth2/userInfo, /logout, découverte OIDC
- [x] P4-L1-F02-T2 (Moyenne) — Authorization code + PKCE, clients publics et confidentiels, scopes et resource servers
- [x] P4-L1-F02-T3 (Moyenne) — Tests avec une bibliothèque OIDC cliente standard
- [x] P4-L1-F02-T4 (Moyenne) — Refresh token OAuth : émission, rotation et révocation testées

## Critère de fin

Un client OIDC standard se connecte au clone.
