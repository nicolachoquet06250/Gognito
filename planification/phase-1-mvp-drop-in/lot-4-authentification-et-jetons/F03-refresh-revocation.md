# P1-L4-F03 — Refresh tokens, REFRESH_TOKEN_AUTH, révocation

- **Priorité** : Critique
- **Rang global d'implémentation** : n°19/83
- **Phase** : 1 — MVP drop-in · **Lot** : 4 — Authentification et jetons
- **Références** : [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md), [ADR-0005](../../../docs/adr/ADR-0005-sessions-challenges-refresh-revocation.md)
- **Statut** : À faire

## Objectif

Renouvellement et révocation réels : GlobalSignOut et RevokeToken.

## Tâches

- [ ] P1-L4-F03-T1 (Critique) — Refresh token opaque haché, lié utilisateur+client, expiration configurable (défaut 30 j)
- [ ] P1-L4-F03-T2 (Critique) — REFRESH_TOKEN_AUTH : nouveaux id/access, refresh non roté par défaut
- [ ] P1-L4-F03-T3 (Critique) — GlobalSignOut révoque tous les refresh de l'utilisateur, RevokeToken un seul
- [ ] P1-L4-F03-T4 (Critique) — JWT déjà émis valides jusqu'à expiration, comportement documenté et testé
- [ ] P1-L4-F03-T5 (Critique) — Tests : refresh avant/après GlobalSignOut, refresh expiré ou d'un autre client

## Critère de fin

Déconnexion globale effective sur le renouvellement, comme le vrai Cognito.
