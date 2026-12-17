# P1-L3-F04 — ForgotPassword, ConfirmForgotPassword, ChangePassword

- **Priorité** : Critique
- **Rang global d'implémentation** : n°16/83
- **Phase** : 1 — MVP drop-in · **Lot** : 3 — Inscription et compte
- **Références** : [SPEC-06](../../../docs/specs/SPEC-06-mots-de-passe-recuperation.md)
- **Statut** : À faire

## Objectif

Récupération et changement de mot de passe de bout en bout en local.

## Tâches

- [ ] P1-L3-F04-T1 (Critique) — ForgotPassword : code de reset livré localement, CodeDeliveryDetails, modes d'énumération du pool
- [ ] P1-L3-F04-T2 (Critique) — ConfirmForgotPassword : code + politique, ancien mot de passe invalide, refresh révoqués
- [ ] P1-L3-F04-T3 (Critique) — ChangePassword : ancien vérifié, nouveau soumis à la politique
- [ ] P1-L3-F04-T4 (Critique) — Argon2id salé au repos, paramètres réduits possibles en mode test
- [ ] P1-L3-F04-T5 (Critique) — Tests : reset complet, ancien mot de passe refusé, mot de passe faible refusé partout

## Critère de fin

Mot de passe oublié testable en local comme en production.
