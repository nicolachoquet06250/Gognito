# P1-L3-F02 — ConfirmSignUp et ResendConfirmationCode

- **Priorité** : Critique
- **Rang global d'implémentation** : n°15/83
- **Phase** : 1 — MVP drop-in · **Lot** : 3 — Inscription et compte
- **Références** : [SPEC-03](../../../docs/specs/SPEC-03-inscription-confirmation-attributs.md)
- **Statut** : À faire

## Objectif

Confirmation par code et renvoi, avec les erreurs exactes du vrai service.

## Tâches

- [x] P1-L3-F02-T1 (Critique) — ConfirmSignUp : code correct → CONFIRMED, faux → CodeMismatch, expiré → ExpiredCode
- [x] P1-L3-F02-T2 (Critique) — Utilisateur déjà confirmé : comportement AWS figé par test
- [x] P1-L3-F02-T3 (Critique) — ResendConfirmationCode : nouveau code, ancien invalidé, débit limité
- [x] P1-L3-F02-T4 (Critique) — Tests du parcours inscription → code local → confirmation

## Critère de fin

Parcours d'inscription complet en local, erreurs fidèles.
