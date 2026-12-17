# P3-L4-F01 — Limites de débit et erreurs restantes

- **Priorité** : Haute
- **Rang global d'implémentation** : n°56/83
- **Phase** : 3 — Fidélité étendue · **Lot** : 4 — Robustesse
- **Références** : [SPEC-10](../../../docs/specs/SPEC-10-securite-limites-non-objectifs.md), [SPEC-01](../../../docs/specs/SPEC-01-protocole-compatibilite-api.md)
- **Statut** : À faire

## Objectif

Reproduire TooManyRequests et LimitExceeded aux bons endroits.

## Tâches

- [ ] P3-L4-F01-T1 (Haute) — Limites configurables : connexions, renvois de codes, inscriptions, par utilisateur et par IP locale
- [ ] P3-L4-F01-T2 (Haute) — Erreurs restantes de la liste EX-01-3 couvertes par tests dédiés
- [ ] P3-L4-F01-T3 (Haute) — Désactivation complète pour les tests de charge locaux

## Critère de fin

Les applications testent aussi leurs écrans d'erreur.
