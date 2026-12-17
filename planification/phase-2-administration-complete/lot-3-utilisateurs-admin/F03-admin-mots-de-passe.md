# P2-L3-F03 — AdminSetUserPassword et AdminResetUserPassword

- **Priorité** : Haute
- **Rang global d'implémentation** : n°45/83
- **Phase** : 2 — Administration complète · **Lot** : 3 — Utilisateurs admin
- **Références** : [SPEC-06](../../../docs/specs/SPEC-06-mots-de-passe-recuperation.md), [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md)
- **Statut** : À faire

## Objectif

Mots de passe posés ou réinitialisés par l'admin, statuts fidèles.

## Tâches

- [ ] P2-L3-F03-T1 (Haute) — AdminSetUserPassword permanent ou temporaire, politique appliquée
- [ ] P2-L3-F03-T2 (Haute) — AdminResetUserPassword : statut RESET_REQUIRED, code de reset livré localement
- [ ] P2-L3-F03-T3 (Haute) — Refresh tokens révoqués aux changements sensibles, comportement testé

## Critère de fin

Réinitialisation admin testable de bout en bout en local.
