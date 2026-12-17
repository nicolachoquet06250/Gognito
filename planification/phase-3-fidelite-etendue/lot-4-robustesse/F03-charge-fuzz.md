# P3-L4-F03 — Charge locale et fuzz du protocole

- **Priorité** : Moyenne
- **Rang global d'implémentation** : n°65/83
- **Phase** : 3 — Fidélité étendue · **Lot** : 4 — Robustesse
- **Références** : [SPEC-12](../../../docs/specs/SPEC-12-tests-conformite.md)
- **Statut** : À faire

## Objectif

Tenir la CI et les tests e2e sans ralentir, ne jamais paniquer.

## Tâches

- [ ] P3-L4-F03-T1 (Moyenne) — Test de charge local : connexions et refresh en parallèle, latences mesurées
- [ ] P3-L4-F03-T2 (Moyenne) — Fuzz des corps JSON et en-têtes : aucune panique, erreurs propres
- [ ] P3-L4-F03-T3 (Moyenne) — Argon2id et RSA ne bloquent pas les autres requêtes (concurrence vérifiée)

## Critère de fin

Le clone tient une suite e2e complète sans flakiness.
