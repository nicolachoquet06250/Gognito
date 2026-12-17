# P0-L2-F03 — CI build, tests et image Docker

- **Priorité** : Haute
- **Rang global d'implémentation** : n°6/83
- **Phase** : 0 — Cadrage et fondations · **Lot** : 2 — Toolchain et qualité
- **Références** : [SPEC-09](../../../docs/specs/SPEC-09-docker-exploitation-locale.md), [SPEC-12](../../../docs/specs/SPEC-12-tests-conformite.md)
- **Statut** : À faire

## Objectif

Automatiser build Go + front, tests et image dès le squelette.

## Tâches

- [x] P0-L2-F03-T1 (Haute) — Workflow CI : go test, typecheck + build front, lint des deux côtés
- [x] P0-L2-F03-T2 (Haute) — Build Docker multi-étapes dans la CI (front puis Go puis scratch)
- [x] P0-L2-F03-T3 (Haute) — Vérification des liens internes docs/planification dans la CI
- [x] P0-L2-F03-T4 (Haute) — Badge et statut CI visibles, échec bloquant sur la PR de phase

## Critère de fin

CI verte sur le squelette, rouge si un test ou un lien casse.
