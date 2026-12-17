# P2-L1-F03 — Configuration MFA et politique du pool

- **Priorité** : Haute
- **Rang global d'implémentation** : n°42/83
- **Phase** : 2 — Administration complète · **Lot** : 1 — Pools et clients CRUD
- **Références** : [SPEC-02](../../../docs/specs/SPEC-02-user-pools-clients-groupes.md), [SPEC-05](../../../docs/specs/SPEC-05-mfa-totp.md), [SPEC-06](../../../docs/specs/SPEC-06-mots-de-passe-recuperation.md)
- **Statut** : À faire

## Objectif

Régler MFA et politique de mot de passe d'un pool existant.

## Tâches

- [ ] P2-L1-F03-T1 (Haute) — GetUserPoolMfaConfig / SetUserPoolMfaConfig (OFF, OPTIONAL, ON)
- [ ] P2-L1-F03-T2 (Haute) — Mise à jour de la politique de mot de passe via UpdateUserPool
- [ ] P2-L1-F03-T3 (Haute) — Effet immédiat vérifié : challenge MFA, refus de mot de passe faible
- [ ] P2-L1-F03-T4 (Haute) — Tests des transitions OFF→OPTIONAL→ON

## Critère de fin

La configuration du pool pilote réellement les parcours.
