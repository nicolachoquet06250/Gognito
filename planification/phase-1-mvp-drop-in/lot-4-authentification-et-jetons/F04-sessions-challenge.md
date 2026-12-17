# P1-L4-F04 — Sessions de challenge opaques

- **Priorité** : Critique
- **Rang global d'implémentation** : n°20/83
- **Phase** : 1 — MVP drop-in · **Lot** : 4 — Authentification et jetons
- **Références** : [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md), [SPEC-05](../../../docs/specs/SPEC-05-mfa-totp.md), [ADR-0005](../../../docs/adr/ADR-0005-sessions-challenges-refresh-revocation.md)
- **Statut** : À faire

## Objectif

L'état serveur des challenges MFA/setup, courte durée et tentatives limitées.

## Tâches

- [ ] P1-L4-F04-T1 (Critique) — Session opaque ≥128 bits hachée, liée pool/client/utilisateur/challenge attendu
- [ ] P1-L4-F04-T2 (Critique) — Durée de vie configurable (défaut 3 min), consommée au succès
- [ ] P1-L4-F04-T3 (Critique) — Session expirée, réutilisée ou mauvais challenge : erreurs documentées par test
- [ ] P1-L4-F04-T4 (Critique) — Nettoyage des sessions expirées

## Critère de fin

Aucun challenge ne peut être rejoué ni prolongé indéfiniment.
