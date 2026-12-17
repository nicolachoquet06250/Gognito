# P4-L4-F02 — GetCredentialsForIdentity simulé

- **Priorité** : Basse
- **Rang global d'implémentation** : n°81/83
- **Phase** : 4 — Extensions · **Lot** : 4 — Identity Pools simulés
- **Références** : [SPEC-11](../../../docs/specs/SPEC-11-couverture-api-phases.md)
- **Statut** : À faire

## Objectif

Credentials AWS temporaires factices mais bien formés pour les tests.

## Tâches

- [x] P4-L4-F02-T1 (Basse) — Credentials temporaires locaux avec expiration, jamais acceptés par AWS
- [x] P4-L4-F02-T2 (Basse) — Rôles simulés selon groupes/claims du jeton
- [x] P4-L4-F02-T3 (Basse) — Documentation explicite du caractère factice

## Critère de fin

Le code client qui demande des credentials ne casse plus en local.
