# P7-L1-F02 — Transport stdio et sécurité locale

- **Priorité** : Critique
- **Rang global d'implémentation** : n°88/91
- **Phase** : 7 — MCP et WebMCP · **Lot** : 1 — Serveur MCP
- **Références** : [SPEC-14](../../../docs/specs/SPEC-14-mcp-webmcp.md), [SPEC-10](../../../docs/specs/SPEC-10-securite-limites-non-objectifs.md)
- **Statut** : Terminé

## Objectif

Mode `gognito -mcp` pour les clients desktop, jeton UI honoré,
désactivation possible.

## Tâches

- [x] P7-L1-F02-T1 (Critique) — gognito -mcp : JSON-RPC par ligne sur stdin/stdout, logs sur stderr, seed et base comme le mode HTTP
- [x] P7-L1-F02-T2 (Haute) — COGNITO_LOCAL_UI_TOKEN exigé sur POST /mcp si configuré (Bearer ou X-Gognito-UI-Token), COGNITO_LOCAL_MCP=off coupe l'endpoint
- [x] P7-L1-F02-T3 (Haute) — Tests Go stdio par pipe et auth jeton

## Critère de fin

Un pipe JSON-RPC initialize + tools/call répond sur stdout seul.
