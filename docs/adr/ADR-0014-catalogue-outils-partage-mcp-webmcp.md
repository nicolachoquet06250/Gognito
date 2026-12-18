# ADR-0014 — Catalogue d'outils unique partagé MCP / WebMCP

- **Statut** : Décidé (Nicolas, 2026-12-18)
- **Date** : 2026-12-18

## Contexte

Nicolas veut accéder à **toutes** les fonctionnalités depuis deux
nouveaux terminaux : un serveur MCP et des outils WebMCP dans le front
(SPEC-14). Deux implémentations séparées divergeraient vite ; la
console parle déjà à une API interne complète (`/_ui/api/*`, ADR-0013).

## Décision

- **Une source de vérité** : `internal/protocole/outils.go` définit le
  catalogue (nom, description, schéma JSON, annotations, routage).
  Chaque outil typé mappe vers l'API interne existante ; quelques
  exécuteurs spéciaux couvrent ce que l'API interne n'expose pas
  (membres de groupe, détail utilisateur, décodage JWT, aide,
  opération Cognito générique).
- **Un exécuteur unique** `ExecuterOutil` sert le serveur MCP
  (`POST /mcp` Streamable HTTP + stdio `gognito -mcp`) et le front
  WebMCP (`GET /_ui/api/outils` + `POST /_ui/api/outils/{nom}`).
  Parité MCP = WebMCP prouvée par test, pas par convention.
- **Zéro dépendance** : JSON-RPC 2.0 et transports écrits en stdlib
  Go (ADR-0001) ; réponse JSON directe en HTTP, pas de SSE (le serveur
  n'émet aucune notification spontanée).
- **Sécurité** : même modèle que l'IHM — jeton
  `COGNITO_LOCAL_UI_TOKEN` honoré sur `/mcp` s'il est configuré,
  `COGNITO_LOCAL_MCP=off` pour couper l'endpoint HTTP. Annotations
  honnêtes : lecture seule vs conséquent/destructif.
- **Front** : enregistrement gracieux via `document.modelContext`
  (`provideContext` puis `registerTool`), repli
  `navigator.modelContext`, silence total si WebMCP est absent ;
  rafraîchissement de l'IHM après chaque exécution.

```mermaid
flowchart LR
    subgraph Binaire["Binaire Go unique"]
        CAT["Catalogue outils.go<br/>46 outils typés + générique"]
        EXEC["ExecuterOutil"]
        MCP["Serveur MCP<br/>POST /mcp + stdio -mcp"]
        API["API interne /_ui/api/*"]
        FRONT["IHM Vue 3 embarquée"]
        CAT --> MCP
        CAT -->|"GET /_ui/api/outils"| FRONT
        MCP --> EXEC
        FRONT -->|"POST /_ui/api/outils/{nom}"| EXEC
        EXEC --> API
    end
    CLIENT["Client MCP desktop / HTTP"] --> MCP
    NAV["Agent navigateur WebMCP"] --> FRONT
```

## Alternatives écartées

- **SDK MCP Go externe** : dépendance et surface inutiles pour
  initialize/tools ; la stdlib suffit et garde le binaire léger.
- **Catalogue dupliqué en TypeScript** : divergence garantie ; le
  front consomme le catalogue serveur.
- **Outil générique seul** (opération + payload) : illisible pour un
  agent ; gardé en complément des outils typés, pas en remplacement.

## Conséquences

- Ajouter une fonctionnalité console = ajouter son outil au catalogue
  (ou vérifier qu'`operation_cognito` la couvre) ; le test de parité
  protège l'égalité des deux terminaux.
- WebMCP reste expérimental côté navigateur (flag Chrome) : la
  dégradation gracieuse est un comportement requis, pas un bug.
