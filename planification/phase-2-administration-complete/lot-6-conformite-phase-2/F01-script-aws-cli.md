# P2-L6-F01 — Script AWS CLI de provisioning de bout en bout

- **Priorité** : Critique
- **Rang global d'implémentation** : n°41/83
- **Phase** : 2 — Administration complète · **Lot** : 6 — Conformité phase 2
- **Références** : [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md), [SPEC-12](../../../docs/specs/SPEC-12-tests-conformite.md)
- **Statut** : À faire

## Objectif

Le même script qu'en production, endpoint local en plus.

## Tâches

- [ ] P2-L6-F01-T1 (Critique) — Script CLI : create-user-pool, create-user-pool-client, groupes, admin-create-user, list-users
- [ ] P2-L6-F01-T2 (Critique) — Même script sans --endpoint-url = script de production, aux identifiants près
- [ ] P2-L6-F01-T3 (Critique) — Intégration du script en test e2e CI

## Critère de fin

Provisionnement CLI prouvé, pas seulement les opérations une à une.
