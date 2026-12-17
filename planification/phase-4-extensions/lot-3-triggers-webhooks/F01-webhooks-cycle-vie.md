# P4-L3-F01 — Webhooks pre-signup, post-confirmation, pre/post-auth

- **Priorité** : Moyenne
- **Rang global d'implémentation** : n°72/83
- **Phase** : 4 — Extensions · **Lot** : 3 — Triggers en webhooks locaux
- **Références** : [SPEC-11](../../../docs/specs/SPEC-11-couverture-api-phases.md)
- **Statut** : À faire

## Objectif

Les Lambda triggers remplacés par des webhooks HTTP locaux.

## Tâches

- [ ] P4-L3-F01-T1 (Moyenne) — Configuration des webhooks par pool, payloads au format des triggers Cognito
- [ ] P4-L3-F01-T2 (Moyenne) — Pre-signup pouvant refuser ou auto-confirmer, post-confirmation, pre/post-authentication
- [ ] P4-L3-F01-T3 (Moyenne) — Timeouts et erreurs de webhook : comportement documenté et testé

## Critère de fin

La logique métier branchée sur les triggers se teste en local.
