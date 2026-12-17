# P1-L7-F01 — Image Docker scratch et compose d'exemple

- **Priorité** : Critique
- **Rang global d'implémentation** : n°24/83
- **Phase** : 1 — MVP drop-in · **Lot** : 7 — Docker et acceptation MVP
- **Références** : [SPEC-09](../../../docs/specs/SPEC-09-docker-exploitation-locale.md), [ADR-0008](../../../docs/adr/ADR-0008-docker-image-scratch-compose.md)
- **Statut** : À faire

## Objectif

Un conteneur, un compose, et ça tourne.

## Tâches

- [ ] P1-L7-F01-T1 (Critique) — Dockerfile multi-étapes : build front, build Go, image scratch non-root, HEALTHCHECK /healthz
- [ ] P1-L7-F01-T2 (Critique) — Compose d'exemple : clone + Mailpit + seed en lecture seule + volume optionnel
- [ ] P1-L7-F01-T3 (Critique) — Multi-architecture amd64/arm64 si publication, sinon build local documenté
- [ ] P1-L7-F01-T4 (Critique) — Tests Docker : démarrage seedé, persistance volume, mode éphémère, arrêt propre
- [ ] P1-L7-F01-T5 (Critique) — Taille d'image mesurée et gardée sous un budget fixé en CI

## Critère de fin

docker compose up → healthcheck vert, connexion seedée possible.
