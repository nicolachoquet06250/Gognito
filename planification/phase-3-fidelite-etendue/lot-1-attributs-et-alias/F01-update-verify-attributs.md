# P3-L1-F01 — UpdateUserAttributes et vérification d'attribut

- **Priorité** : Haute
- **Rang global d'implémentation** : n°55/83
- **Phase** : 3 — Fidélité étendue · **Lot** : 1 — Attributs et alias
- **Références** : [SPEC-03](../../../docs/specs/SPEC-03-inscription-confirmation-attributs.md)
- **Statut** : À faire

## Objectif

Modifier ses attributs et vérifier email/téléphone par code local.

## Tâches

- [x] P3-L1-F01-T1 (Haute) — UpdateUserAttributes, DeleteUserAttributes avec jeton d'accès
- [x] P3-L1-F01-T2 (Haute) — GetUserAttributeVerificationCode, VerifyUserAttribute, email_verified/phone_number_verified à jour
- [x] P3-L1-F01-T3 (Haute) — Attributs en lecture seule ou inconnus : erreurs fidèles
- [x] P3-L1-F01-T4 (Haute) — Tests modification, vérification par code local, claims des nouveaux jetons

## Critère de fin

Le profil utilisateur se gère comme en production.
