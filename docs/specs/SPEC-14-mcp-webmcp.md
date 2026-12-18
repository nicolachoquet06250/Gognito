# SPEC-14 — Serveur MCP et outils WebMCP

- **Statut** : Décidé (Nicolas, 2026-12-18) : « Rajoute un serveur mcp
  ainsi que des outils WebMCP sur la partie front ! Je dois pouvoir
  accéder à toutes les fonctionnalités disponibles depuis ces 2
  nouveaux terminaux »
- **Phase** : 7 — MCP et WebMCP (version 1.1.0)

## 1. Intention

Tout ce que la console permet doit être pilotable par un agent IA, par
deux terminaux : un **serveur MCP** intégré au binaire (clients desktop
en stdio, clients HTTP en Streamable HTTP) et des **outils WebMCP**
enregistrés par l'IHM Vue 3 dans le navigateur. Même catalogue, mêmes
résultats, annotations honnêtes (lecture seule vs action conséquente).

## 2. Architecture

```mermaid
flowchart TB
    AGENT["Agent IA / client MCP"] -->|"stdio : gognito -mcp"| MCP["Serveur MCP intégré<br/>JSON-RPC 2.0"]
    AGENT -->|"Streamable HTTP : POST /mcp"| MCP
    NAV["Agent dans le navigateur"] -->|"WebMCP document.modelContext"| FRONT["IHM Vue 3 /ui/<br/>enregistre le catalogue"]
    MCP --> CAT["Catalogue d'outils unique<br/>internal/protocole/outils.go"]
    FRONT -->|"GET /_ui/api/outils"| CAT
    FRONT -->|"POST /_ui/api/outils/{nom}"| EXEC["Exécuteur unique"]
    MCP --> EXEC
    EXEC --> API["API interne /_ui/api/*<br/>(surface de la console)"]
    EXEC --> OPS["Opérations Cognito<br/>(outil operation_cognito)"]
```

## 3. Exigences fonctionnelles

- **EX-14-1** — Serveur MCP dans le binaire, sans dépendance externe :
  transport **Streamable HTTP** sur `POST /mcp` et transport **stdio**
  via `gognito -mcp` (logs sur stderr, stdout réservé au JSON-RPC).
- **EX-14-2** — Protocole JSON-RPC 2.0 : `initialize` (négociation de
  `protocolVersion` 2024-11-05 / 2025-03-26 / 2025-06-18,
  `serverInfo` gognito + version du binaire), `notifications/initialized`
  (202 sans corps en HTTP), `ping`, `tools/list`, `tools/call`.
  Outil inconnu : erreur `-32602` ; méthode inconnue : `-32601` ;
  erreur métier : résultat `isError` avec message lisible.
- **EX-14-3** — Catalogue **exhaustif et unique** (source de vérité
  côté Go) couvrant toute la console : état, aide, réglages,
  réinitialisation, annuaires CRUD, applications CRUD, groupes CRUD et
  membres, utilisateurs CRUD/statut/mot de passe/MFA (détail),
  codes locaux, testeur de connexion et challenge, décodage de jeton,
  seed (état, export), fidélité étendue (attributs custom, tags,
  import CSV, appareils, domaines, resource servers, identity
  providers), extensions (lecture, webhooks triggers, identity pools
  CRUD, passkeys en lecture). Un outil générique `operation_cognito`
  (nom d'opération + payload AWS JSON) complète l'accès au reste de la
  surface API, sans remplacer les outils typés.
- **EX-14-4** — Chaque outil porte nom, description humaine, schéma
  JSON d'entrée et annotations honnêtes : `readOnlyHint`/`readOnly`
  pour les lectures, `destructiveHint` pour les suppressions et la
  réinitialisation, `consequential` pour toute mutation (WebMCP).
- **EX-14-5** — WebMCP côté front : l'IHM récupère le catalogue
  (`GET /_ui/api/outils`) et l'enregistre via `document.modelContext`
  (`provideContext`, sinon `registerTool`), repli
  `navigator.modelContext`. Absent du navigateur : aucun enregistrement,
  aucune erreur console. L'exécution passe par
  `POST /_ui/api/outils/{nom}` (même exécuteur que MCP) et rafraîchit
  l'IHM affichée.
- **EX-14-6** — Parité prouvée par test : `tools/list` MCP =
  catalogue = `GET /_ui/api/outils` WebMCP, noms et annotations.
- **EX-14-7** — Sécurité locale cohérente avec l'IHM : si
  `COGNITO_LOCAL_UI_TOKEN` est configuré, `POST /mcp` exige le jeton
  (`Authorization: Bearer …` ou `X-Gognito-UI-Token`) ; sinon accès
  local uniquement, comme la console. `COGNITO_LOCAL_MCP=off`
  désactive l'endpoint HTTP. Développement local uniquement, jamais
  d'exposition Internet (SPEC-10).

## 4. Critères d'acceptation

- Un client MCP stdio et un client HTTP listent les outils et
  exécutent état, création d'annuaire et liste d'utilisateurs contre
  le binaire réel seedé.
- Dans un Chrome avec WebMCP activé, la console expose le même
  catalogue et un outil de lecture répond ; une mutation rafraîchit
  l'écran.
- Suite complète verte, tests protocole/parité/auth/stdio et tests
  Vitest d'enregistrement inclus.
