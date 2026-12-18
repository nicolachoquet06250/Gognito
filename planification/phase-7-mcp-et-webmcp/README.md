# Phase 7 — MCP et WebMCP

Demandée par Nicolas le 2026-12-18 : serveur MCP intégré au binaire
et outils WebMCP dans le front, avec accès à **toutes** les
fonctionnalités depuis les deux terminaux (SPEC-14, ADR-0014).

**3 lots · 5 fonctionnalités · 14 tâches** (totaux portés à
91 fonctionnalités et 334 tâches).

- [Serveur MCP](lot-1-serveur-mcp/README.md)
- [Outils WebMCP](lot-2-outils-webmcp/README.md)
- [Documentation et preuves](lot-3-docs-et-preuves/README.md)

Version cible : **1.1.0**. Critère de fin : catalogue unique
exhaustif exposé à parité en MCP (HTTP + stdio) et WebMCP, prouvé
par tests et par appels réels sur le binaire seedé.
