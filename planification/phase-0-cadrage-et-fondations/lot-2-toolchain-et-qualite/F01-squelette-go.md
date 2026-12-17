# P0-L2-F01 — Squelette Go du binaire unique

- **Priorité** : Critique
- **Rang global d'implémentation** : n°3/83
- **Phase** : 0 — Cadrage et fondations · **Lot** : 2 — Toolchain et qualité
- **Références** : [ADR-0001](../../../docs/adr/ADR-0001-go-stdlib-binaire-unique.md), [ADR-0011](../../../docs/adr/ADR-0011-architecture-modulaire-operations.md)
- **Statut** : À faire

## Objectif

Poser le module Go et l'arborescence en couches protocole → domaine → stockage.

## Tâches

- [x] P0-L2-F01-T1 (Critique) — Initialiser le module Go, cmd/ du binaire, packages protocole/domaine/stockage/ihm
- [x] P0-L2-F01-T2 (Critique) — Serveur HTTP minimal : GET /healthz et POST / répondant l'erreur d'opération inconnue
- [x] P0-L2-F01-T3 (Critique) — Horloge et générateur aléatoire injectables dans le domaine (tests d'expiration)
- [x] P0-L2-F01-T4 (Critique) — go vet + premier test unitaire verts en local

## Critère de fin

Le binaire démarre, /healthz répond, les tests passent.
