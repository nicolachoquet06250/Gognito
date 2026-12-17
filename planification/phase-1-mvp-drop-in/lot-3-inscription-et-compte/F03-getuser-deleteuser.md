# P1-L3-F03 — GetUser et DeleteUser

- **Priorité** : Haute
- **Rang global d'implémentation** : n°28/83
- **Phase** : 1 — MVP drop-in · **Lot** : 3 — Inscription et compte
- **Références** : [SPEC-03](../../../docs/specs/SPEC-03-inscription-confirmation-attributs.md), [SPEC-05](../../../docs/specs/SPEC-05-mfa-totp.md)
- **Statut** : À faire

## Objectif

Lire son compte avec le jeton d'accès, le supprimer proprement.

## Tâches

- [ ] P1-L3-F03-T1 (Haute) — Validation du jeton d'accès : signature, expiration, token_use=access, pool
- [ ] P1-L3-F03-T2 (Haute) — GetUser : attributs, statut, UserMFASettingList et PreferredMfaSetting
- [ ] P1-L3-F03-T3 (Haute) — DeleteUser : suppression du compte et révocation des refresh tokens
- [ ] P1-L3-F03-T4 (Haute) — Tests : jeton invalide/expiré → NotAuthorizedException

## Critère de fin

ArduinoBlock lit l'état TOTP via GetUser comme en production.
