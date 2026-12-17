# P1-L1-F03 — Stockage SQLite et migrations

- **Priorité** : Critique
- **Rang global d'implémentation** : n°10/83
- **Phase** : 1 — MVP drop-in · **Lot** : 1 — Socle serveur et protocole
- **Références** : [ADR-0003](../../../docs/adr/ADR-0003-stockage-sqlite.md), [ADR-0011](../../../docs/adr/ADR-0011-architecture-modulaire-operations.md)
- **Statut** : À faire

## Objectif

Persister l'état dans un fichier unique, ou en mémoire pour les tests.

## Tâches

- [ ] P1-L1-F03-T1 (Critique) — Interface de stockage du domaine + implémentation mémoire pour les tests unitaires
- [ ] P1-L1-F03-T2 (Critique) — Driver SQLite pur Go (CGO_ENABLED=0), schéma versionné et migrations au démarrage
- [ ] P1-L1-F03-T3 (Critique) — Modes fichier sur volume et éphémère choisis par configuration
- [ ] P1-L1-F03-T4 (Critique) — Tests : persistance entre redémarrages, base vierge, migration idempotente

## Critère de fin

État conservé sur volume, reparti du seed en mode éphémère.
