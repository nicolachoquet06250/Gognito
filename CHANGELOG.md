# Changelog

Format [Keep a Changelog](https://keepachangelog.com/fr/1.1.0/).
Versionnement : fichier racine `VERSION`, tags `vX.Y.Z` posés par
Nicolas à la publication.

## [1.4.0] — 2026-12-22

### Ajouté
- `COGNITO_LOCAL_FAST_HASH=on` : hachage de mot de passe léger
  (Argon2id réduit) pour les suites de tests, éteint par défaut,
  annoncé au démarrage quand il est allumé (PR #20).

### Corrigé
- CORS comme le vrai Cognito : les en-têtes demandés par le
  navigateur sont repris, Amplify en navigateur peut appeler
  Gognito (PR #17).
- Le paramètre `Username` accepte le `sub` d'un compte local,
  comme la documentation AWS l'annonce (PR #18).
- Comptes fédérés vus et déliés comme chez AWS : statut
  `EXTERNAL_PROVIDER`, username préfixé avec sa casse, attribut
  `identities` dans l'administration (PR #19).
- Un code TOTP ne sert qu'une fois : un code rejoué dans sa
  fenêtre est refusé, et `VerifySoftwareToken` refuse comme AWS
  (PR #21).

## [1.3.0] — 2026-12-18

### Ajouté
- Enrôlement TOTP dans le Testeur de connexion de la console :
  annuaire en double authentification obligatoire et compte non
  enrôlé → écran d'enrôlement avec QR code otpauth et secret
  copiable, validation du premier code, puis jetons. En MFA
  optionnel, bouton d'activation volontaire après connexion.
  Deux outils MCP/WebMCP correspondants (catalogue : 48 outils).

## [1.2.1] — 2026-12-18

### Corrigé
- Page blanche de la console après création d'un utilisateur sans groupe :
  l'API IHM renvoyait `"groups": null` (slice Go nil) et le rendu Vue
  plantait. Toutes les listes/maps de l'API IHM sortent désormais en
  `[]`/`{}`, jamais `null`, avec défense côté front et tests de
  régression des deux côtés.

### Modifié
- Libellés IHM relus avec Nicolas : « Groupes d'utilisateurs » devient
  « Annuaires », « Seed » devient « Données de départ », « Fidélité
  étendue » devient « Fonctions avancées » (EN : Directories, Seed data,
  Advanced features). Dernière tâche du kanban fermée : 334/334.

## [1.2.0] — 2026-12-18

### Ajouté
- Logo officiel Gognito (badge magenta au G gopher, inspiré du logo
  Cognito, stylisé) : version carrée dans la console (sidebar et
  favicon) et version horizontale « G + ognition » en tête du README.

## [1.1.2] — 2026-12-18

### Modifié
- Documentation : `COGNITO_LOCAL_CODE_DELIVERY` expliqué proprement
  (section « Livraison des codes locaux » du README, valeurs `log` et
  `log,smtp`, variables SMTP, guide Docker et guide d'intégration
  locale). Aucun changement de comportement.

## [1.1.1] — 2026-12-18

### Modifié
- Kanban : tâche provisioning e2e (`P2-L6-F01-T3`) fermée avec preuve
  CI consignée (workflow vert de façon répétée, run #29 sur `v1.1.0`
  en 52 s) — 333/334 tâches, 90/91 fonctionnalités. Aucun changement
  de comportement.

## [1.1.0] — 2026-12-18

### Ajouté
- Serveur MCP intégré au binaire (phase 7, version 1.1.0) :
  transport Streamable HTTP sur `POST /mcp` et stdio via
  `gognito -mcp`, JSON-RPC 2.0 (initialize, ping, tools/list,
  tools/call), jeton `COGNITO_LOCAL_UI_TOKEN` honoré,
  `COGNITO_LOCAL_MCP=off` pour couper l'endpoint HTTP.
- Outils WebMCP dans l'IHM Vue 3 : même catalogue de 46 outils
  (45 typés + `operation_cognito` générique) couvrant toute la console,
  enregistré via `document.modelContext`, annotations
  readOnly/consequential honnêtes, rafraîchissement de l'écran après
  exécution, silence total si WebMCP absent du navigateur.
- Parité MCP = WebMCP prouvée par test ; guide
  `docs/guide-mcp-webmcp.md`, SPEC-14, ADR-0014.

## [1.0.2] — 2026-12-18

### Corrigé
- IHM : sur écran bas, la sidebar déborde sous son fond sombre sur le
  fond clair de la page (zone blanche, entrées illisibles). Sidebar
  défilante et compactée sous 860 px de hauteur.

## [1.0.1] — 2026-12-17

### Modifié
- Découplage complet d'ArduinoBlock Studio : Gognito est un projet
  utilitaire autonome qui reproduit les fonctionnalités d'Amazon
  Cognito, sans lien avec une application cliente particulière.
  Tâches d'acceptation applicative retirées du kanban (318/320),
  guide d'acceptation remplacé par un guide d'intégration locale
  générique, seed d'exemple renommé en valeurs génériques
  (`eu-west-3_Exemple`, `gognito-exemple-web`).

## [1.0.0] — 2026-12-17

Première release publique. Le périmètre planifié (phases 0 à 5) est
livré et prouvé contre de vraies bibliothèques clientes ; ce qui reste
ouvert dépend de la CI ou de Docker (voir « Limites connues »).

### Ajouté
- Packaging release : `scripts/release.sh` (linux/amd64+arm64,
  darwin/amd64+arm64, windows/amd64, archives reproductibles,
  checksums SHA256, SBOM CycloneDX des modules Go), workflow prêt à
  copier `ci/release.yml` (tag `v*` → artefacts + release GitHub +
  image GHCR multi-arch).
- `gognito -version` et aide `--help` propre ; en-têtes de sécurité
  (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`)
  sur toutes les réponses.
- `SECURITY.md`, `CONTRIBUTING.md`, notes de release
  (`docs/release-1.0.0.md`).

## [0.6.0] — 2026-12-17

### Ajouté
- IHM : Vue Router, recherche globale Ctrl+K, filtre par groupe, lien
  fiche utilisateur → codes en attente, états vide/chargement/erreur,
  tests IHM automatisés (Vitest), pages hébergées en Vue 3.
- Conformité externe prouvée contre le binaire réel : jose (JWKS),
  openid-client (discovery + code/PKCE), SDK AWS Go v2, aws-amplify
  (signUp, SRP, MFA TOTP) — `tests/conformance/`.
- Scripts Docker multi-arch et tests conteneur, jobs CI prêts à
  copier (`ci/`), guide d'acceptation ArduinoBlock.

### Corrigé
- Suffixes d'ID de pool pouvant contenir `_`, incompatibles avec le
  parsing SRP d'Amplify : identifiants désormais alphanumériques
  comme AWS.

## [0.5.0] — 2026-12-17

### Ajouté
- Hosted UI locale et OAuth2/OIDC par pool (discovery, authorization
  code + PKCE, implicit, `client_credentials`, userInfo, logout).
- Fédération simulée (IdP OIDC intégré, liaison de comptes, SAML
  simulé non signé), triggers `LambdaConfig` en webhooks locaux
  (dont `CUSTOM_CHALLENGE`), identity pools simulés.
- Passwordless `USER_AUTH` (OTP email/SMS) et WebAuthn réel
  (attestation/assertion vérifiées, stdlib).

## [0.4.0] — 2026-12-17

### Ajouté
- Attributs `custom:*` typés, vérification d'attribut par code local,
  alias email/téléphone, prévention d'énumération.
- SMS MFA simulé, choix du facteur, rotation du refresh token,
  appareils de confiance et SRP d'appareil.
- Import d'utilisateurs CSV, tags, domaines/resource servers/
  identity providers simulés, limite de débit, fuzz du protocole.

## [0.3.0] — 2026-12-17

### Ajouté
- Administration complète : CRUD pools/clients/groupes/utilisateurs,
  `ListUsers` avec filtres et pagination, `AdminInitiateAuth`,
  challenge `NEW_PASSWORD_REQUIRED`.
- SRP (`USER_SRP_AUTH`) compatible SDK AWS/Amplify.
- IHM complète (CRUD, export seed YAML, aide, i18n FR/EN).

## [0.2.0] — 2026-12-17

### Ajouté
- MVP drop-in : les 14 opérations utilisées par ArduinoBlock Studio,
  JWT RS256 + JWKS local, `cognito:groups`, TOTP réel, seed YAML
  idempotent, codes locaux, IHM branchée sur les vraies données.
- Image Docker multi-étapes scratch, compose d'exemple avec Mailpit.

## [0.1.0] — 2026-12-17

### Ajouté
- Squelette Go du binaire unique, IHM Vue 3 embarquée (`go:embed`),
  specs fonctionnelles et ADR avec diagrammes Mermaid, planification
  en phases/lots/tâches, licence MIT.

## Limites connues (1.0.0)

- **Développement local uniquement** : ne pas exposer, ne pas
  utiliser en production, comptes de test seulement.
- Signature SigV4 des appels admin acceptée mais non vérifiée
  (ADR-0009).
- Fédération et SMS simulés, credentials Identity Pools factices,
  import CSV sans S3 réel : rien ne parle à AWS.
- Docker multi-arch validé en CI le 2026-12-17 (image GHCR publique) ;
  e2e CI du script de provisioning encore à activer.
