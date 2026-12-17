# P3-L3-F02 — Tags de ressources

- **Priorité** : Basse
- **Rang global d'implémentation** : n°67/83
- **Phase** : 3 — Fidélité étendue · **Lot** : 3 — Admin étendu
- **Références** : [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md)
- **Statut** : À faire

## Objectif

TagResource et famille sur les pools.

## Tâches

- [x] P3-L3-F02-T1 (Basse) — TagResource, UntagResource, ListTagsForResource sur l'ARN local du pool
- [x] P3-L3-F02-T2 (Basse) — Tags visibles dans DescribeUserPool et l'IHM
- [x] P3-L3-F02-T3 (Basse) — Tests ajout, retrait, pool inexistant

## Critère de fin

Les scripts qui taguent leurs pools ne cassent plus en local.
