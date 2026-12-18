# Guide MCP et WebMCP

Gognito expose **toutes les fonctionnalités de la console** à un agent
IA, par deux terminaux qui partagent le même catalogue d'outils
(SPEC-14, ADR-0014) : un **serveur MCP** intégré au binaire et des
**outils WebMCP** enregistrés par l'IHM dans le navigateur.

> Développement local uniquement : ces terminaux ont les mêmes pouvoirs
> que la console (création, suppression, réinitialisation). Ne les
> exposez jamais sur Internet. Si `COGNITO_LOCAL_UI_TOKEN` est
> configuré, `/mcp` exige ce jeton ; `COGNITO_LOCAL_MCP=off` coupe
> l'endpoint HTTP.

## Serveur MCP — stdio (clients desktop)

Le client lance le binaire en mode MCP ; stdout est réservé au
JSON-RPC, les logs partent sur stderr. Configuration type (Claude
Desktop, Cursor, etc.) :

```json
{
  "mcpServers": {
    "gognito": {
      "command": "/chemin/vers/gognito",
      "args": ["-mcp", "-db", "/chemin/vers/gognito.db", "-seed", "/chemin/vers/cognito-seed.yaml"]
    }
  }
}
```

Sans `-db`, la base `gognito.db` du répertoire courant est utilisée ;
`-db :memory:` donne un environnement éphémère seedé à chaque
démarrage.

## Serveur MCP — HTTP (Streamable HTTP)

Avec Gognito déjà lancé (`./gognito`, Docker, compose…) :

- URL : `http://localhost:9229/mcp`
- Transport : Streamable HTTP, réponses JSON directes.
- Jeton si configuré : `Authorization: Bearer <COGNITO_LOCAL_UI_TOKEN>`
  ou `X-Gognito-UI-Token: <jeton>`.

Exemples `curl` :

```bash
# initialize
curl -s http://localhost:9229/mcp -H 'Content-Type: application/json' -d '{
  "jsonrpc":"2.0","id":1,"method":"initialize",
  "params":{"protocolVersion":"2025-03-26","capabilities":{},
            "clientInfo":{"name":"curl","version":"0"}}}'

# Lister les outils
curl -s http://localhost:9229/mcp -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'

# État, création d'annuaire, utilisateurs
curl -s http://localhost:9229/mcp -H 'Content-Type: application/json' -d '{
  "jsonrpc":"2.0","id":3,"method":"tools/call",
  "params":{"name":"gognito_etat","arguments":{}}}'
curl -s http://localhost:9229/mcp -H 'Content-Type: application/json' -d '{
  "jsonrpc":"2.0","id":4,"method":"tools/call",
  "params":{"name":"annuaire_creer","arguments":{"name":"demo","mfa":"OPTIONAL"}}}'
curl -s http://localhost:9229/mcp -H 'Content-Type: application/json' -d '{
  "jsonrpc":"2.0","id":5,"method":"tools/call",
  "params":{"name":"utilisateurs_lister","arguments":{"poolId":"eu-west-3_Exemple"}}}'
```

## Catalogue d'outils

46 outils typés couvrent : état/aide/réglages/réinitialisation,
annuaires, applications, groupes et membres, utilisateurs (CRUD,
statut, mot de passe, détail MFA), codes locaux, testeur de connexion
et challenge, décodage de jeton, seed (état, export), fidélité
étendue (attributs custom, tags, import CSV, appareils, domaines,
resource servers, identity providers) et extensions (lecture,
webhooks triggers, identity pools, passkeys en lecture).

L'outil `operation_cognito` complète l'accès : nom d'opération +
payload AWS JSON, pour toute opération Cognito implémentée
(`SignUp`, `AdminCreateUser`, `ListUsers`…).

Annotations : les lectures sont `readOnly`, les mutations
`consequential`, les suppressions et la réinitialisation en plus
`destructive`. Un agent bien élevé demande confirmation avant les
outils conséquents.

## WebMCP — outils dans le navigateur

L'IHM (`http://localhost:9229/ui/`) enregistre le même catalogue via
`document.modelContext` dès qu'il est disponible ; sinon elle ne fait
rien, sans erreur. Chaque exécution passe par l'API interne et
rafraîchit l'écran affiché.

WebMCP est expérimental dans Chrome : activez les flags
`WebMCP`, `WebMCPTesting` et `DevToolsWebMCPSupport`
(`chrome://flags`, ou `--enable-features=WebMCP,WebMCPTesting,DevToolsWebMCPSupport`
au lancement), puis ouvrez la console. Pour vérifier depuis un agent
qui contrôle le navigateur : les outils doivent apparaître avec les
mêmes noms que `tools/list` MCP (parité testée en CI), par exemple
`gognito_etat` en lecture seule et `annuaire_supprimer` en
conséquent/destructif.

## Dépannage

- `401` sur `/mcp` : `COGNITO_LOCAL_UI_TOKEN` est configuré, envoyez
  le jeton en Bearer ou `X-Gognito-UI-Token`.
- `404` sur `/mcp` : `COGNITO_LOCAL_MCP=off`, ou binaire antérieur à
  la 1.1.0.
- Aucun outil WebMCP dans le navigateur : flags Chrome absents ou
  version de Chrome sans WebMCP — comportement normal, la console
  reste pleinement utilisable à la main.
- Client stdio muet : vérifiez que rien d'autre n'écrit sur stdout
  (les logs Gognito partent sur stderr en mode `-mcp`).
