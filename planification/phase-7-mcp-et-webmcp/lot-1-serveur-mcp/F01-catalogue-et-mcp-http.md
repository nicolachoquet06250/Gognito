# P7-L1-F01 — Catalogue d'outils unique et serveur MCP HTTP

- **Priorité** : Critique
- **Rang global d'implémentation** : n°87/91
- **Phase** : 7 — MCP et WebMCP · **Lot** : 1 — Serveur MCP
- **Références** : [SPEC-14](../../../docs/specs/SPEC-14-mcp-webmcp.md), [ADR-0014](../../../docs/adr/ADR-0014-catalogue-outils-partage-mcp-webmcp.md)
- **Statut** : Terminé

## Objectif

Catalogue exhaustif unique (46 outils typés + opération générique)
et serveur MCP Streamable HTTP sur `POST /mcp`.

## Tâches

- [x] P7-L1-F01-T1 (Critique) — Catalogue outils.go : définitions, schémas JSON, annotations honnêtes, routage vers l'API interne + exécuteurs spéciaux
- [x] P7-L1-F01-T2 (Critique) — JSON-RPC 2.0 : initialize négociée, notifications 202, ping, tools/list, tools/call, erreurs -32601/-32602 et isError métier
- [x] P7-L1-F01-T3 (Critique) — Tests Go protocole + parité catalogue MCP = WebMCP

## Critère de fin

Un client HTTP liste et appelle les outils contre le binaire réel.
