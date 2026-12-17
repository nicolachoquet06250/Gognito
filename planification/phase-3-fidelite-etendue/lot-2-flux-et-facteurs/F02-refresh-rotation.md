# P3-L2-F02 — GetTokensFromRefreshToken et rotation du refresh

- **Priorité** : Moyenne
- **Rang global d'implémentation** : n°60/83
- **Phase** : 3 — Fidélité étendue · **Lot** : 2 — Flux et facteurs supplémentaires
- **Références** : [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md)
- **Statut** : À faire

## Objectif

Les variantes modernes du renouvellement de session.

## Tâches

- [ ] P3-L2-F02-T1 (Moyenne) — GetTokensFromRefreshToken avec client et SecretHash
- [ ] P3-L2-F02-T2 (Moyenne) — Rotation du refresh token configurable par client, ancien token invalidé
- [ ] P3-L2-F02-T3 (Moyenne) — Tests rotation activée/désactivée, réutilisation d'un ancien token refusée

## Critère de fin

Les clients récents des SDK renouvellent leurs jetons.
