# P2-L2-F02 — Membres des groupes et claim cognito:groups

- **Priorité** : Critique
- **Rang global d'implémentation** : n°38/83
- **Phase** : 2 — Administration complète · **Lot** : 2 — Groupes
- **Références** : [SPEC-02](../../../docs/specs/SPEC-02-user-pools-clients-groupes.md), [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md)
- **Statut** : À faire

## Objectif

L'appartenance aux groupes reflétée dans les jetons émis ensuite.

## Tâches

- [ ] P2-L2-F02-T1 (Critique) — AdminAddUserToGroup, AdminRemoveUserFromGroup, ListUsersInGroup, AdminListGroupsForUser
- [ ] P2-L2-F02-T2 (Critique) — Claim cognito:groups à jour dans id et access tokens après ajout/retrait
- [ ] P2-L2-F02-T3 (Critique) — Tests : ajout super-admin → claim présent, retrait → claim absent aux nouveaux jetons

## Critère de fin

Les rôles ArduinoBlock se pilotent par API admin locale.
