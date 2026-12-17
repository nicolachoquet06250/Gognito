# P2-L3-F04 — ListUsers avec filtres et pagination

- **Priorité** : Haute
- **Rang global d'implémentation** : n°46/83
- **Phase** : 2 — Administration complète · **Lot** : 3 — Utilisateurs admin
- **Références** : [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md)
- **Statut** : À faire

## Objectif

Retrouver des utilisateurs comme avec l'AWS CLI.

## Tâches

- [ ] P2-L3-F04-T1 (Haute) — ListUsers : Limit, PaginationToken, filtres email/username/status documentés
- [ ] P2-L3-F04-T2 (Haute) — Résultats stables et triés, pagination sans doublon ni oubli
- [ ] P2-L3-F04-T3 (Haute) — Tests sur un pool seedé de plusieurs dizaines d'utilisateurs
- [ ] P2-L3-F04-T4 (Haute) — Cohérence ListUsers et ListUsersInGroup sur le même jeu de données

## Critère de fin

aws cognito-idp list-users fonctionne contre le clone.
