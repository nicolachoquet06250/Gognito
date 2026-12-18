# P7-L3-F02 — Preuves réelles et version 1.1.0

- **Priorité** : Critique
- **Rang global d'implémentation** : n°91/91
- **Phase** : 7 — MCP et WebMCP · **Lot** : 3 — Documentation et preuves
- **Références** : [SPEC-14](../../../docs/specs/SPEC-14-mcp-webmcp.md), [SPEC-12](../../../docs/specs/SPEC-12-tests-conformite.md)
- **Statut** : Terminé

## Objectif

Preuves en conditions réelles, suite verte, version mineure.

## Tâches

- [x] P7-L3-F02-T1 (Critique) — Binaire réel seedé : appels MCP HTTP (état, création annuaire, utilisateurs) et pipe stdio JSON-RPC
- [x] P7-L3-F02-T2 (Haute) — Vérification WebMCP réelle via le pont Chrome headless sur l'IHM locale (list + appel lecture), ou limite documentée précisément
- [x] P7-L3-F02-T3 (Critique) — bash scripts/test.sh vert, VERSION 1.1.0, placeholder web/dist restauré, aucun artefact

## Critère de fin

Les deux terminaux répondent en réel sur le binaire 1.1.0.
