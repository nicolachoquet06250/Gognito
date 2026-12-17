# P2-L3-F02 — AdminGet/Update/Delete/Disable/Enable/Confirm

- **Priorité** : Haute
- **Rang global d'implémentation** : n°44/83
- **Phase** : 2 — Administration complète · **Lot** : 3 — Utilisateurs admin
- **Références** : [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md)
- **Statut** : À faire

## Objectif

Le cycle de vie complet d'un utilisateur côté admin.

## Tâches

- [x] P2-L3-F02-T1 (Haute) — AdminGetUser, AdminUpdateUserAttributes, AdminDeleteUser
- [x] P2-L3-F02-T2 (Haute) — AdminDisableUser/AdminEnableUser : connexion et refresh refusés quand désactivé, données lisibles
- [x] P2-L3-F02-T3 (Haute) — AdminConfirmSignUp sans code
- [x] P2-L3-F02-T4 (Haute) — Tests de chaque transition et de ses effets sur la connexion

## Critère de fin

Aucun état utilisateur n'exige de toucher la base à la main.
