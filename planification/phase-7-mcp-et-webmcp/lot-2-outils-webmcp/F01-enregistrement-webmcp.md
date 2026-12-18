# P7-L2-F01 — Enregistrement WebMCP dans l'IHM Vue 3

- **Priorité** : Critique
- **Rang global d'implémentation** : n°89/91
- **Phase** : 7 — MCP et WebMCP · **Lot** : 2 — Outils WebMCP
- **Références** : [SPEC-14](../../../docs/specs/SPEC-14-mcp-webmcp.md), [ADR-0014](../../../docs/adr/ADR-0014-catalogue-outils-partage-mcp-webmcp.md)
- **Statut** : Terminé

## Objectif

L'IHM enregistre le catalogue serveur via document.modelContext,
exécute via l'API interne et se rafraîchit.

## Tâches

- [x] P7-L2-F01-T1 (Critique) — GET /_ui/api/outils + POST /_ui/api/outils/{nom} : catalogue et exécution partagés avec MCP
- [x] P7-L2-F01-T2 (Critique) — web/src/webmcp.ts : provideContext/registerTool, repli navigator.modelContext, absence gracieuse, annotations readOnly/consequential, rafraîchissement IHM
- [x] P7-L2-F01-T3 (Haute) — Tests Vitest : enregistrement mocké, replis, absence, exécution + rafraîchissement

## Critère de fin

Chrome WebMCP voit le même catalogue que tools/list MCP.
