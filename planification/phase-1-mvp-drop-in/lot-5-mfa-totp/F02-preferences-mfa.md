# P1-L5-F02 — SetUserMFAPreference et état MFA dans GetUser

- **Priorité** : Haute
- **Rang global d'implémentation** : n°29/83
- **Phase** : 1 — MVP drop-in · **Lot** : 5 — MFA TOTP
- **Références** : [SPEC-05](../../../docs/specs/SPEC-05-mfa-totp.md)
- **Statut** : À faire

## Objectif

Activer/désactiver le TOTP et le facteur préféré, état lisible par le client.

## Tâches

- [x] P1-L5-F02-T1 (Haute) — SetUserMFAPreference : Enabled/PreferredMfa pour le facteur logiciel
- [x] P1-L5-F02-T2 (Haute) — GetUser reflète UserMFASettingList et PreferredMfaSetting
- [x] P1-L5-F02-T3 (Haute) — Désactivation refusée proprement si le pool exige MFA ON (cas documenté)
- [x] P1-L5-F02-T4 (Haute) — Tests activation, désactivation, relecture via GetUser

## Critère de fin

ArduinoBlock voit et pilote l'état TOTP comme en production.
