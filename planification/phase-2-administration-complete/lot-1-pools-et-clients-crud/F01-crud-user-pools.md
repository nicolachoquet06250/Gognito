# P2-L1-F01 — CRUD des user pools

- **Priorité** : Critique
- **Rang global d'implémentation** : n°36/83
- **Phase** : 2 — Administration complète · **Lot** : 1 — Pools et clients CRUD
- **Références** : [SPEC-02](../../../docs/specs/SPEC-02-user-pools-clients-groupes.md), [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md)
- **Statut** : À faire

## Objectif

Créer et configurer des pools par l'API Admin, comme dans la console AWS.

## Tâches

- [x] P2-L1-F01-T1 (Critique) — CreateUserPool avec politique de mot de passe, MFA, schéma d'attributs à la création
- [x] P2-L1-F01-T2 (Critique) — DescribeUserPool, UpdateUserPool, DeleteUserPool, ListUserPools avec pagination
- [x] P2-L1-F01-T3 (Critique) — Erreurs fidèles : pool inexistant → ResourceNotFoundException, jamais de 500
- [x] P2-L1-F01-T4 (Critique) — Tests CRUD complets et isolation entre pools créés par API

## Critère de fin

Un script crée un pool utilisable immédiatement.
