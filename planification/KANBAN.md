# Kanban — clone de Cognito en Go

**Global : 338/338 tâches terminées · 0 en cours · 92/92 fonctionnalités terminées**

Généré par `scripts/kanban.py` depuis les fichiers de fonctionnalités — ne pas éditer à la main.

## Phase 0 — Cadrage et fondations

28/28 tâches terminées · 0 en cours · 7/7 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
  done[Terminé]
    P0-L1-F01[P0-L1-F01 · Critique · Validation des décisions ouvertes · 4 tâches]
    P0-L1-F02[P0-L1-F02 · Critique · Dépôt Git et conventions de travail · 4 tâches]
    P0-L2-F01[P0-L2-F01 · Critique · Squelette Go du binaire unique · 4 tâches]
    P0-L2-F02[P0-L2-F02 · Critique · Squelette Vue 3 embarqué via go:embed · 4 tâches]
    P0-L1-F03[P0-L1-F03 · Haute · Maquette de l'IHM Vue 3 · 5 tâches]
    P0-L2-F03[P0-L2-F03 · Haute · CI build, tests et image Docker · 4 tâches]
    P0-L2-F04[P0-L2-F04 · Moyenne · Scripts de développement · 3 tâches]
```

## Phase 1 — MVP drop-in

119/119 tâches terminées · 0 en cours · 27/27 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
  done[Terminé]
    P1-L1-F01[P1-L1-F01 · Critique · Configuration, logs structurés, healthz · 4 tâches]
    P1-L1-F02[P1-L1-F02 · Critique · Routeur AWS JSON 1.1 et erreurs AWS · 6 tâches]
    P1-L1-F03[P1-L1-F03 · Critique · Stockage SQLite et migrations · 4 tâches]
    P1-L1-F04[P1-L1-F04 · Critique · Modèle de domaine pools/clients/utilisateurs/groupes · 4 tâches]
    P1-L2-F01[P1-L2-F01 · Critique · Seed déclaratif YAML idempotent · 6 tâches]
    P1-L2-F02[P1-L2-F02 · Critique · Codes de confirmation et de réinitialisation · 4 tâches]
    P1-L3-F01[P1-L3-F01 · Critique · SignUp, politique de mot de passe, SecretHash · 6 tâches]
    P1-L3-F02[P1-L3-F02 · Critique · ConfirmSignUp et ResendConfirmationCode · 4 tâches]
    P1-L3-F04[P1-L3-F04 · Critique · ForgotPassword, ConfirmForgotPassword, ChangePassword · 5 tâches]
    P1-L4-F01[P1-L4-F01 · Critique · InitiateAuth USER_PASSWORD_AUTH · 5 tâches]
    P1-L4-F02[P1-L4-F02 · Critique · JWT RS256, claims Cognito et JWKS · 6 tâches]
    P1-L4-F03[P1-L4-F03 · Critique · Refresh tokens, REFRESH_TOKEN_AUTH, révocation · 5 tâches]
    P1-L4-F04[P1-L4-F04 · Critique · Sessions de challenge opaques · 4 tâches]
    P1-L5-F01[P1-L5-F01 · Critique · AssociateSoftwareToken et VerifySoftwareToken · 4 tâches]
    P1-L5-F03[P1-L5-F03 · Critique · Challenges SOFTWARE_TOKEN_MFA et MFA_SETUP · 4 tâches]
    P1-L6-F01[P1-L6-F01 · Critique · API interne /_ui/api et garde-fous · 4 tâches]
    P1-L7-F01[P1-L7-F01 · Critique · Image Docker scratch et compose d'exemple · 5 tâches]
    P1-L7-F02[P1-L7-F02 · Critique · Tests de conformité du MVP · 4 tâches]
    P1-L2-F03[P1-L2-F03 · Haute · Livraison locale : logs, Mailpit, /_dev/codes · 5 tâches]
    P1-L3-F03[P1-L3-F03 · Haute · GetUser et DeleteUser · 4 tâches]
    P1-L5-F02[P1-L5-F02 · Haute · SetUserMFAPreference et état MFA dans GetUser · 4 tâches]
    P1-L6-F02[P1-L6-F02 · Haute · Shell IHM et design system · 5 tâches]
    P1-L6-F03[P1-L6-F03 · Haute · Vue d'ensemble et configuration à copier · 3 tâches]
    P1-L6-F04[P1-L6-F04 · Haute · Consultation pools, applications, groupes, utilisateurs · 4 tâches]
    P1-L6-F05[P1-L6-F05 · Haute · Codes et messages locaux dans l'IHM · 3 tâches]
    P1-L6-F06[P1-L6-F06 · Haute · Testeur de connexion et décodage JWT · 4 tâches]
    P1-L7-F04[P1-L7-F04 · Moyenne · Documentation de démarrage rapide et limites · 3 tâches]
```

## Phase 2 — Administration complète

67/67 tâches terminées · 0 en cours · 19/19 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
  done[Terminé]
    P2-L1-F01[P2-L1-F01 · Critique · CRUD des user pools · 4 tâches]
    P2-L1-F02[P2-L1-F02 · Critique · CRUD des clients d'application · 4 tâches]
    P2-L2-F02[P2-L2-F02 · Critique · Membres des groupes et claim cognito:groups · 3 tâches]
    P2-L3-F01[P2-L3-F01 · Critique · AdminCreateUser et invitation locale · 4 tâches]
    P2-L4-F01[P2-L4-F01 · Critique · AdminInitiateAuth et NEW_PASSWORD_REQUIRED · 4 tâches]
    P2-L6-F01[P2-L6-F01 · Critique · Script AWS CLI de provisioning de bout en bout · 3 tâches]
    P2-L1-F03[P2-L1-F03 · Haute · Configuration MFA et politique du pool · 4 tâches]
    P2-L2-F01[P2-L2-F01 · Haute · CRUD des groupes · 3 tâches]
    P2-L3-F02[P2-L3-F02 · Haute · AdminGet/Update/Delete/Disable/Enable/Confirm · 4 tâches]
    P2-L3-F03[P2-L3-F03 · Haute · AdminSetUserPassword et AdminResetUserPassword · 3 tâches]
    P2-L3-F04[P2-L3-F04 · Haute · ListUsers avec filtres et pagination · 4 tâches]
    P2-L4-F02[P2-L4-F02 · Haute · USER_SRP_AUTH et challenge PASSWORD_VERIFIER · 5 tâches]
    P2-L5-F01[P2-L5-F01 · Haute · IHM : CRUD pools et applications · 4 tâches]
    P2-L5-F02[P2-L5-F02 · Haute · IHM : CRUD utilisateurs et groupes · 5 tâches]
    P2-L6-F02[P2-L6-F02 · Haute · Compatibilité Amplify sur SRP · 2 tâches]
    P2-L4-F03[P2-L4-F03 · Moyenne · AdminUserGlobalSignOut et AdminSetUserMFAPreference · 3 tâches]
    P2-L5-F03[P2-L5-F03 · Moyenne · IHM : seed exportable et réglages locaux · 3 tâches]
    P2-L5-F04[P2-L5-F04 · Moyenne · IHM : aide contextuelle et anglais · 3 tâches]
    P2-L6-F03[P2-L6-F03 · Moyenne · Matrice SPEC-11 et documentation phase 2 · 2 tâches]
```

## Phase 3 — Fidélité étendue

48/48 tâches terminées · 0 en cours · 14/14 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
  done[Terminé]
    P3-L1-F01[P3-L1-F01 · Haute · UpdateUserAttributes et vérification d'attribut · 4 tâches]
    P3-L4-F01[P3-L4-F01 · Haute · Limites de débit et erreurs restantes · 3 tâches]
    P3-L1-F02[P3-L1-F02 · Moyenne · AddCustomAttributes et attributs custom:* · 3 tâches]
    P3-L1-F03[P3-L1-F03 · Moyenne · Alias de connexion et prévention d'énumération · 3 tâches]
    P3-L2-F01[P3-L2-F01 · Moyenne · SMS MFA simulé et choix du facteur · 4 tâches]
    P3-L2-F02[P3-L2-F02 · Moyenne · GetTokensFromRefreshToken et rotation du refresh · 3 tâches]
    P3-L2-F03[P3-L2-F03 · Moyenne · Appareils de confiance · 4 tâches]
    P3-L3-F01[P3-L3-F01 · Moyenne · Import d'utilisateurs CSV · 5 tâches]
    P3-L3-F03[P3-L3-F03 · Moyenne · Domaines, resource servers, identity providers simulés · 4 tâches]
    P3-L4-F02[P3-L4-F02 · Moyenne · Pagination, filtres et messages d'erreur exhaustifs · 3 tâches]
    P3-L4-F03[P3-L4-F03 · Moyenne · Charge locale et fuzz du protocole · 3 tâches]
    P3-L4-F04[P3-L4-F04 · Moyenne · IHM : écrans de la fidélité étendue · 3 tâches]
    P3-L3-F02[P3-L3-F02 · Basse · Tags de ressources · 3 tâches]
    P3-L3-F04[P3-L3-F04 · Basse · AdminDeleteUserAttributes et appareils admin · 3 tâches]
```

## Phase 4 — Extensions

45/45 tâches terminées · 0 en cours · 15/15 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
  done[Terminé]
    P4-L1-F01[P4-L1-F01 · Moyenne · Pages de connexion hébergées · 3 tâches]
    P4-L1-F02[P4-L1-F02 · Moyenne · OAuth2 authorization code, PKCE, userinfo, logout · 4 tâches]
    P4-L2-F01[P4-L2-F01 · Moyenne · Fournisseur d'identité OIDC simulé · 3 tâches]
    P4-L3-F01[P4-L3-F01 · Moyenne · Webhooks pre-signup, post-confirmation, pre/post-auth · 3 tâches]
    P4-L4-F01[P4-L4-F01 · Moyenne · GetId et GetOpenIdToken · 3 tâches]
    P4-L5-F01[P4-L5-F01 · Moyenne · Connexion par code email/SMS (USER_AUTH) · 3 tâches]
    P4-L5-F02[P4-L5-F02 · Moyenne · WebAuthn et passkeys · 3 tâches]
    P4-L1-F03[P4-L1-F03 · Basse · Clients OAuth, scopes et consentement · 3 tâches]
    P4-L2-F02[P4-L2-F02 · Basse · Liaison de comptes fédérés · 3 tâches]
    P4-L2-F03[P4-L2-F03 · Basse · SAML simulé · 3 tâches]
    P4-L3-F02[P4-L3-F02 · Basse · Challenge personnalisé via webhook · 3 tâches]
    P4-L3-F03[P4-L3-F03 · Basse · Custom message et migration d'utilisateur · 3 tâches]
    P4-L4-F02[P4-L4-F02 · Basse · GetCredentialsForIdentity simulé · 3 tâches]
    P4-L4-F03[P4-L4-F03 · Basse · Rôles simulés par groupe et claim · 2 tâches]
    P4-L5-F03[P4-L5-F03 · Basse · Choix et préférences de facteurs modernes · 3 tâches]
```

## Phase 6 — phase-6-release-1-0

13/13 tâches terminées · 0 en cours · 4/4 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
  done[Terminé]
    P6-L1-F01[P6-L1-F01 · Haute · Binaires multi-plateformes reproductibles · 4 tâches]
    P6-L1-F02[P6-L1-F02 · Haute · CHANGELOG et notes de release · 2 tâches]
    P6-L2-F01[P6-L2-F01 · Haute · Workflow de release et image GHCR · 3 tâches]
    P6-L3-F01[P6-L3-F01 · Moyenne · Durcissement release et docs d'installation · 4 tâches]
```

## Phase 7 — phase-7-mcp-et-webmcp

14/14 tâches terminées · 0 en cours · 5/5 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
  done[Terminé]
    P7-L1-F01[P7-L1-F01 · Critique · Catalogue d'outils unique et serveur MCP HTTP · 3 tâches]
    P7-L1-F02[P7-L1-F02 · Critique · Transport stdio et sécurité locale · 3 tâches]
    P7-L2-F01[P7-L2-F01 · Critique · Enregistrement WebMCP dans l'IHM Vue 3 · 3 tâches]
    P7-L3-F02[P7-L3-F02 · Critique · Preuves réelles et version 1.1.0 · 3 tâches]
    P7-L3-F01[P7-L3-F01 · Haute · Spec, ADR, guide et README · 2 tâches]
```

## Phase 8 — phase-8-ameliorations-console

4/4 tâches terminées · 0 en cours · 1/1 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
  done[Terminé]
    P8-L1-F01[P8-L1-F01 · Haute · Enrôlement TOTP dans le testeur de connexion · 4 tâches]
```

## Tâches — En cours

_Aucune._

## Tâches — Terminé

- [P0-L1-F01-T1](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F01-validation-decisions-ouvertes.md) (Critique) — Trancher le nom du projet (Gognito ou autre) et le périmètre User Pools d'abord
- [P0-L1-F01-T2](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F01-validation-decisions-ouvertes.md) (Critique) — Valider port 9229, seed YAML et endpoint dev /_dev/codes (activé ou non par défaut)
- [P0-L1-F01-T3](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F01-validation-decisions-ouvertes.md) (Critique) — Choisir licence et visibilité du dépôt (public/privé)
- [P0-L1-F01-T4](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F01-validation-decisions-ouvertes.md) (Critique) — Passer les ADR proposés en Décidé ou les ajuster, en traçant chaque changement
- [P0-L1-F02-T1](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F02-depot-conventions.md) (Critique) — Créer le dépôt Git (nom validé en P0-L1-F01) et y poser docs/ et planification/
- [P0-L1-F02-T2](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F02-depot-conventions.md) (Critique) — Écrire AGENTS.md : specs/ADR/kanban mis à jour dans le même changement que le code, une branche et une PR par phase, merge réservé à Nicolas
- [P0-L1-F02-T3](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F02-depot-conventions.md) (Critique) — Écrire le README racine (but, local uniquement, démarrage rapide visé) et .gitignore (Go, Node, SQLite, .env)
- [P0-L1-F02-T4](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F02-depot-conventions.md) (Critique) — Définir le versionnement (fichier VERSION) et le format des messages de commit avec ID de tâche
- [P0-L2-F01-T1](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F01-squelette-go.md) (Critique) — Initialiser le module Go, cmd/ du binaire, packages protocole/domaine/stockage/ihm
- [P0-L2-F01-T2](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F01-squelette-go.md) (Critique) — Serveur HTTP minimal : GET /healthz et POST / répondant l'erreur d'opération inconnue
- [P0-L2-F01-T3](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F01-squelette-go.md) (Critique) — Horloge et générateur aléatoire injectables dans le domaine (tests d'expiration)
- [P0-L2-F01-T4](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F01-squelette-go.md) (Critique) — go vet + premier test unitaire verts en local
- [P0-L2-F02-T1](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F02-squelette-vue-embed.md) (Critique) — Initialiser web/ : Vue 3 + TypeScript + Vite, Vue Router, page d'accueil IHM minimale
- [P0-L2-F02-T2](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F02-squelette-vue-embed.md) (Critique) — Brancher go:embed sur web/dist, service /ui/ avec fallback SPA et cache des assets hashés
- [P0-L2-F02-T3](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F02-squelette-vue-embed.md) (Critique) — Proxy Vite dev vers le binaire Go pour le rechargement à chaud
- [P0-L2-F02-T4](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F02-squelette-vue-embed.md) (Critique) — Vérifier qu'un binaire construit seul sert l'IHM sans Node ni fichier externe
- [P0-L1-F03-T1](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) (Haute) — Maquetter vue d'ensemble, pools, applications, utilisateurs, groupes (libellés humains + terme AWS)
- [P0-L1-F03-T2](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) (Haute) — Maquetter codes locaux, testeur de connexion avec décodage JWT, seed et réglages
- [P0-L1-F03-T3](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) (Haute) — Définir le design system : thèmes clair/sombre/système, sidebar, états vides guidants, confirmations destructives
- [P0-L1-F03-T4](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) (Haute) — Faire valider la maquette par Nicolas et archiver les captures de référence
- [P0-L1-F03-T5](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) (Haute) — Décliner chaque écran en états vide, chargement et erreur
- [P0-L2-F03-T1](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F03-ci-build-tests.md) (Haute) — Workflow CI : go test, typecheck + build front, lint des deux côtés
- [P0-L2-F03-T2](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F03-ci-build-tests.md) (Haute) — Build Docker multi-étapes dans la CI (front puis Go puis scratch)
- [P0-L2-F03-T3](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F03-ci-build-tests.md) (Haute) — Vérification des liens internes docs/planification dans la CI
- [P0-L2-F03-T4](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F03-ci-build-tests.md) (Haute) — Badge et statut CI visibles, échec bloquant sur la PR de phase
- [P0-L2-F04-T1](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F04-scripts-dev.md) (Moyenne) — Makefile ou scripts/ : dev (Go + Vite), test, build, docker, kanban
- [P0-L2-F04-T2](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F04-scripts-dev.md) (Moyenne) — Script de démarrage compose local avec seed d'exemple et Mailpit
- [P0-L2-F04-T3](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F04-scripts-dev.md) (Moyenne) — Documentation des commandes dans le README racine
- [P1-L1-F01-T1](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F01-configuration-logs-healthz.md) (Critique) — Variables COGNITO_LOCAL_* : port 9229, adresse d'écoute, base, seed, livraison des codes, niveau de log, IHM on/off
- [P1-L1-F01-T2](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F01-configuration-logs-healthz.md) (Critique) — Logs structurés stdout sans secret ni jeton complet, avertissement local uniquement au démarrage
- [P1-L1-F01-T3](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F01-configuration-logs-healthz.md) (Critique) — GET /healthz pour compose/CI et arrêt propre sur SIGTERM
- [P1-L1-F01-T4](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F01-configuration-logs-healthz.md) (Critique) — Tests de configuration : défauts, surcharges, valeurs invalides refusées clairement
- [P1-L1-F02-T1](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F02-routeur-aws-json.md) (Critique) — POST / : dispatch par X-Amz-Target AWSCognitoIdentityProviderService.<Opération>
- [P1-L1-F02-T2](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F02-routeur-aws-json.md) (Critique) — Erreurs {__type, message} avec les noms d'exceptions AWS et bons codes HTTP
- [P1-L1-F02-T3](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F02-routeur-aws-json.md) (Critique) — Opération inconnue ou non implémentée : erreur explicite nommant l'opération
- [P1-L1-F02-T4](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F02-routeur-aws-json.md) (Critique) — CORS Access-Control-Allow-Origin configurable, * par défaut comme le vrai service
- [P1-L1-F02-T5](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F02-routeur-aws-json.md) (Critique) — Tests filaires : en-têtes, corps, erreurs, opération inconnue
- [P1-L1-F02-T6](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F02-routeur-aws-json.md) (Critique) — Journaliser opération, durée et statut sans jamais journaliser le corps
- [P1-L1-F03-T1](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F03-stockage-sqlite.md) (Critique) — Interface de stockage du domaine + implémentation mémoire pour les tests unitaires
- [P1-L1-F03-T2](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F03-stockage-sqlite.md) (Critique) — Driver SQLite pur Go (CGO_ENABLED=0), schéma versionné et migrations au démarrage
- [P1-L1-F03-T3](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F03-stockage-sqlite.md) (Critique) — Modes fichier sur volume et éphémère choisis par configuration
- [P1-L1-F03-T4](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F03-stockage-sqlite.md) (Critique) — Tests : persistance entre redémarrages, base vierge, migration idempotente
- [P1-L1-F04-T1](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F04-modele-domaine.md) (Critique) — Entités pool (politique mot de passe, MFA, schéma d'attributs), client (secret, flux, durées), utilisateur (statut, attributs), groupe (précédence)
- [P1-L1-F04-T2](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F04-modele-domaine.md) (Critique) — Isolation stricte entre pools : mêmes emails indépendants d'un pool à l'autre
- [P1-L1-F04-T3](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F04-modele-domaine.md) (Critique) — Identifiants au format Cognito : pool <région>_<suffixe>, clientId, sub UUID
- [P1-L1-F04-T4](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F04-modele-domaine.md) (Critique) — Tests unitaires du domaine sans HTTP ni base
- [P1-L2-F01-T1](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F01-seed-yaml.md) (Critique) — Parsing et validation stricte du YAML : pools, clients, groupes, utilisateurs, TOTP pré-enrôlé
- [P1-L2-F01-T2](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F01-seed-yaml.md) (Critique) — Application idempotente : créer le manquant, préserver l'existant, reset:true explicite
- [P1-L2-F01-T3](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F01-seed-yaml.md) (Critique) — IDs de pool/client imposables pour un .env client stable
- [P1-L2-F01-T4](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F01-seed-yaml.md) (Critique) — Seed d'exemple générique : super-admin/support/finance, nicolas@exemple.fr avec TOTP
- [P1-L2-F01-T5](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F01-seed-yaml.md) (Critique) — Tests : double démarrage sans doublon, seed invalide refusé avec message clair
- [P1-L2-F01-T6](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F01-seed-yaml.md) (Critique) — Valider le seed contre le schéma d'attributs et la politique du pool avant application
- [P1-L2-F02-T1](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F02-codes-confirmation-reset.md) (Critique) — Génération 6 chiffres, stockage haché, expiration configurable par type de code
- [P1-L2-F02-T2](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F02-codes-confirmation-reset.md) (Critique) — Limite de tentatives et invalidation du code précédent au renvoi
- [P1-L2-F02-T3](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F02-codes-confirmation-reset.md) (Critique) — Vérification : CodeMismatchException, ExpiredCodeException, code consommé au succès
- [P1-L2-F02-T4](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F02-codes-confirmation-reset.md) (Critique) — Tests avec horloge injectable : expiration, tentatives, renvoi
- [P1-L3-F01-T1](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F01-signup-secret-hash.md) (Critique) — SignUp : création UNCONFIRMED, sub stable, UserAttributes, CodeDeliveryDetails
- [P1-L3-F01-T2](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F01-signup-secret-hash.md) (Critique) — Politique de mot de passe du pool appliquée : InvalidPasswordException
- [P1-L3-F01-T3](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F01-signup-secret-hash.md) (Critique) — Doublon : UsernameExistsException ; normalisation de casse documentée et testée
- [P1-L3-F01-T4](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F01-signup-secret-hash.md) (Critique) — SecretHash HMAC vérifié en temps constant quand le client a un secret
- [P1-L3-F01-T5](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F01-signup-secret-hash.md) (Critique) — Attributs requis du schéma vérifiés à l'inscription
- [P1-L3-F01-T6](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F01-signup-secret-hash.md) (Critique) — Tests des cas nominaux et des trois erreurs
- [P1-L3-F02-T1](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F02-confirm-resend.md) (Critique) — ConfirmSignUp : code correct → CONFIRMED, faux → CodeMismatch, expiré → ExpiredCode
- [P1-L3-F02-T2](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F02-confirm-resend.md) (Critique) — Utilisateur déjà confirmé : comportement AWS figé par test
- [P1-L3-F02-T3](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F02-confirm-resend.md) (Critique) — ResendConfirmationCode : nouveau code, ancien invalidé, débit limité
- [P1-L3-F02-T4](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F02-confirm-resend.md) (Critique) — Tests du parcours inscription → code local → confirmation
- [P1-L3-F04-T1](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F04-forgot-change-password.md) (Critique) — ForgotPassword : code de reset livré localement, CodeDeliveryDetails, modes d'énumération du pool
- [P1-L3-F04-T2](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F04-forgot-change-password.md) (Critique) — ConfirmForgotPassword : code + politique, ancien mot de passe invalide, refresh révoqués
- [P1-L3-F04-T3](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F04-forgot-change-password.md) (Critique) — ChangePassword : ancien vérifié, nouveau soumis à la politique
- [P1-L3-F04-T4](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F04-forgot-change-password.md) (Critique) — Argon2id salé au repos, paramètres réduits possibles en mode test
- [P1-L3-F04-T5](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F04-forgot-change-password.md) (Critique) — Tests : reset complet, ancien mot de passe refusé, mot de passe faible refusé partout
- [P1-L4-F01-T1](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F01-initiate-auth-password.md) (Critique) — Vérification identifiants, compte confirmé/activé, SecretHash, flux autorisé sur le client
- [P1-L4-F01-T2](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F01-initiate-auth-password.md) (Critique) — Erreurs fidèles : NotAuthorized, UserNotFound, UserNotConfirmed
- [P1-L4-F01-T3](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F01-initiate-auth-password.md) (Critique) — Limitation locale des échecs répétés, désactivable pour les tests
- [P1-L4-F01-T4](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F01-initiate-auth-password.md) (Critique) — Aiguillage vers challenge MFA ou émission directe des jetons
- [P1-L4-F01-T5](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F01-initiate-auth-password.md) (Critique) — Tests nominaux, mauvais mot de passe, non confirmé, flux interdit
- [P1-L4-F02-T1](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F02-jwt-jwks.md) (Critique) — Paire RSA 2048 par pool générée et persistée, kid stable, signature RS256
- [P1-L4-F02-T2](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F02-jwt-jwks.md) (Critique) — Claims id token : sub, aud, iss local, exp, token_use, cognito:username, attributs, cognito:groups
- [P1-L4-F02-T3](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F02-jwt-jwks.md) (Critique) — Claims access token : client_id, scope, token_use=access, cognito:groups
- [P1-L4-F02-T4](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F02-jwt-jwks.md) (Critique) — GET /{userPoolId}/.well-known/jwks.json au même chemin relatif que le vrai service
- [P1-L4-F02-T5](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F02-jwt-jwks.md) (Critique) — Tests de vérification avec une bibliothèque JWT standard (jose côté client de test)
- [P1-L4-F02-T6](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F02-jwt-jwks.md) (Critique) — kid inconnu ou jeton d'un autre pool rejetés proprement par les opérations à jeton
- [P1-L4-F03-T1](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F03-refresh-revocation.md) (Critique) — Refresh token opaque haché, lié utilisateur+client, expiration configurable (défaut 30 j)
- [P1-L4-F03-T2](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F03-refresh-revocation.md) (Critique) — REFRESH_TOKEN_AUTH : nouveaux id/access, refresh non roté par défaut
- [P1-L4-F03-T3](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F03-refresh-revocation.md) (Critique) — GlobalSignOut révoque tous les refresh de l'utilisateur, RevokeToken un seul
- [P1-L4-F03-T4](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F03-refresh-revocation.md) (Critique) — JWT déjà émis valides jusqu'à expiration, comportement documenté et testé
- [P1-L4-F03-T5](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F03-refresh-revocation.md) (Critique) — Tests : refresh avant/après GlobalSignOut, refresh expiré ou d'un autre client
- [P1-L4-F04-T1](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F04-sessions-challenge.md) (Critique) — Session opaque ≥128 bits hachée, liée pool/client/utilisateur/challenge attendu
- [P1-L4-F04-T2](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F04-sessions-challenge.md) (Critique) — Durée de vie configurable (défaut 3 min), consommée au succès
- [P1-L4-F04-T3](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F04-sessions-challenge.md) (Critique) — Session expirée, réutilisée ou mauvais challenge : erreurs documentées par test
- [P1-L4-F04-T4](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F04-sessions-challenge.md) (Critique) — Nettoyage des sessions expirées
- [P1-L5-F01-T1](phase-1-mvp-drop-in/lot-5-mfa-totp/F01-associate-verify-totp.md) (Critique) — Secret base32 RFC 6238 (SHA-1, 30 s, 6 chiffres, fenêtre ±1), inactif avant vérification
- [P1-L5-F01-T2](phase-1-mvp-drop-in/lot-5-mfa-totp/F01-associate-verify-totp.md) (Critique) — VerifySoftwareToken : Status SUCCESS, code faux → erreur fidèle
- [P1-L5-F01-T3](phase-1-mvp-drop-in/lot-5-mfa-totp/F01-associate-verify-totp.md) (Critique) — Secret TOTP chiffré AES-256-GCM au repos, jamais journalisé ni réaffiché
- [P1-L5-F01-T4](phase-1-mvp-drop-in/lot-5-mfa-totp/F01-associate-verify-totp.md) (Critique) — Tests avec générateur TOTP déterministe et horloge injectable
- [P1-L5-F03-T1](phase-1-mvp-drop-in/lot-5-mfa-totp/F03-challenge-totp-setup.md) (Critique) — Connexion TOTP actif → challenge SOFTWARE_TOKEN_MFA + Session
- [P1-L5-F03-T2](phase-1-mvp-drop-in/lot-5-mfa-totp/F03-challenge-totp-setup.md) (Critique) — RespondToAuthChallenge SOFTWARE_TOKEN_MFA_CODE : jetons si code valide, erreur fidèle sinon
- [P1-L5-F03-T3](phase-1-mvp-drop-in/lot-5-mfa-totp/F03-challenge-totp-setup.md) (Critique) — Pool MFA ON sans facteur enrôlé → challenge MFA_SETUP avec AssociateSoftwareToken par Session
- [P1-L5-F03-T4](phase-1-mvp-drop-in/lot-5-mfa-totp/F03-challenge-totp-setup.md) (Critique) — Tests : bon code, mauvais code, session expirée, parcours super-admin
- [P1-L6-F01-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F01-api-interne-ihm.md) (Critique) — Endpoints /_ui/api/* : vue d'ensemble, pools, clients, groupes, utilisateurs, codes, testeur
- [P1-L6-F01-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F01-api-interne-ihm.md) (Critique) — Aucun secret réaffiché après création ; jetons seulement via le testeur à la demande
- [P1-L6-F01-T3](phase-1-mvp-drop-in/lot-6-ihm-socle/F01-api-interne-ihm.md) (Critique) — COGNITO_LOCAL_UI=off désactive IHM et API interne ; jeton d'accès optionnel par environnement
- [P1-L6-F01-T4](phase-1-mvp-drop-in/lot-6-ihm-socle/F01-api-interne-ihm.md) (Critique) — Tests d'API interne : lecture, actions simples, désactivation
- [P1-L7-F01-T1](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F01-image-docker-compose.md) (Critique) — Dockerfile multi-étapes : build front, build Go, image scratch non-root, HEALTHCHECK /healthz
- [P1-L7-F01-T2](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F01-image-docker-compose.md) (Critique) — Compose d'exemple : clone + Mailpit + seed en lecture seule + volume optionnel
- [P1-L7-F01-T3](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F01-image-docker-compose.md) (Critique) — Multi-architecture amd64/arm64 si publication, sinon build local documenté
- [P1-L7-F01-T4](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F01-image-docker-compose.md) (Critique) — Tests Docker : démarrage seedé, persistance volume, mode éphémère, arrêt propre
- [P1-L7-F01-T5](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F01-image-docker-compose.md) (Critique) — Taille d'image mesurée et gardée sous un budget fixé en CI
- [P1-L7-F02-T1](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F02-tests-conformite-mvp.md) (Critique) — Tests d'intégration HTTP des 14 opérations P1, formes de réponses et d'erreurs
- [P1-L7-F02-T2](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F02-tests-conformite-mvp.md) (Critique) — Test SDK AWS Go v2 contre le clone (endpoint seul changé)
- [P1-L7-F02-T3](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F02-tests-conformite-mvp.md) (Critique) — Test client HTTP brut reproduisant les appels d'un client Cognito typique, vérification JWKS incluse
- [P1-L7-F02-T4](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F02-tests-conformite-mvp.md) (Critique) — Matrice SPEC-11 : chaque opération P1 couverte par au moins un test
- [P1-L2-F03-T1](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F03-livraison-locale-codes.md) (Haute) — Codes toujours dans les logs structurés (utilisateur, type, expiration)
- [P1-L2-F03-T2](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F03-livraison-locale-codes.md) (Haute) — Envoi SMTP optionnel vers Mailpit avec email de confirmation/reset lisible
- [P1-L2-F03-T3](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F03-livraison-locale-codes.md) (Haute) — GET /_dev/codes désactivé par défaut, avertissement au démarrage quand actif
- [P1-L2-F03-T4](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F03-livraison-locale-codes.md) (Haute) — POST /_dev/reset optionnel : vider puis réappliquer le seed
- [P1-L2-F03-T5](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F03-livraison-locale-codes.md) (Haute) — Tests des trois canaux et de leur désactivation
- [P1-L3-F03-T1](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F03-getuser-deleteuser.md) (Haute) — Validation du jeton d'accès : signature, expiration, token_use=access, pool
- [P1-L3-F03-T2](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F03-getuser-deleteuser.md) (Haute) — GetUser : attributs, statut, UserMFASettingList et PreferredMfaSetting
- [P1-L3-F03-T3](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F03-getuser-deleteuser.md) (Haute) — DeleteUser : suppression du compte et révocation des refresh tokens
- [P1-L3-F03-T4](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F03-getuser-deleteuser.md) (Haute) — Tests : jeton invalide/expiré → NotAuthorizedException
- [P1-L5-F02-T1](phase-1-mvp-drop-in/lot-5-mfa-totp/F02-preferences-mfa.md) (Haute) — SetUserMFAPreference : Enabled/PreferredMfa pour le facteur logiciel
- [P1-L5-F02-T2](phase-1-mvp-drop-in/lot-5-mfa-totp/F02-preferences-mfa.md) (Haute) — GetUser reflète UserMFASettingList et PreferredMfaSetting
- [P1-L5-F02-T3](phase-1-mvp-drop-in/lot-5-mfa-totp/F02-preferences-mfa.md) (Haute) — Désactivation refusée proprement si le pool exige MFA ON (cas documenté)
- [P1-L5-F02-T4](phase-1-mvp-drop-in/lot-5-mfa-totp/F02-preferences-mfa.md) (Haute) — Tests activation, désactivation, relecture via GetUser
- [P1-L6-F02-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F02-shell-design-system.md) (Haute) — Sidebar de navigation, en-tête avec avertissement local discret, fil d'Ariane
- [P1-L6-F02-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F02-shell-design-system.md) (Haute) — Thèmes clair/sombre/système, responsive mobile, navigation clavier, contrastes vérifiés
- [P1-L6-F02-T3](phase-1-mvp-drop-in/lot-6-ihm-socle/F02-shell-design-system.md) (Haute) — Composants de base : tableaux, recherche, badges de statut, confirmations, états vides guidants
- [P1-L6-F02-T4](phase-1-mvp-drop-in/lot-6-ihm-socle/F02-shell-design-system.md) (Haute) — Libellés humains + terme AWS en sous-titre, français par défaut
- [P1-L6-F02-T5](phase-1-mvp-drop-in/lot-6-ihm-socle/F02-shell-design-system.md) (Haute) — Recherche globale au clavier sur pools, utilisateurs et groupes
- [P1-L6-F03-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F03-vue-ensemble.md) (Haute) — État du service, endpoint, compteurs pools/utilisateurs/groupes, derniers codes émis
- [P1-L6-F03-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F03-vue-ensemble.md) (Haute) — Variables d'environnement à copier en un clic pour l'application cliente
- [P1-L6-F03-T3](phase-1-mvp-drop-in/lot-6-ihm-socle/F03-vue-ensemble.md) (Haute) — États vides guidants quand aucun pool n'est seedé
- [P1-L6-F04-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F04-consultation-pools-utilisateurs.md) (Haute) — Liste et fiche des groupes d'utilisateurs (politique mot de passe, MFA expliqués)
- [P1-L6-F04-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F04-consultation-pools-utilisateurs.md) (Haute) — Applications : flux autorisés libellés humainement, durées de jetons, secret jamais réaffiché
- [P1-L6-F04-T3](phase-1-mvp-drop-in/lot-6-ihm-socle/F04-consultation-pools-utilisateurs.md) (Haute) — Utilisateurs : recherche, filtres statut/groupe, fiche attributs/groupes/MFA, actions simples confirmées
- [P1-L6-F04-T4](phase-1-mvp-drop-in/lot-6-ihm-socle/F04-consultation-pools-utilisateurs.md) (Haute) — Groupes : membres et précédence
- [P1-L6-F05-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F05-codes-locaux-ihm.md) (Haute) — Liste des codes émis : utilisateur, type, code, expiration, copier en un clic
- [P1-L6-F05-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F05-codes-locaux-ihm.md) (Haute) — Rafraîchissement automatique et distinction confirmation/reset/SMS simulé
- [P1-L6-F05-T3](phase-1-mvp-drop-in/lot-6-ihm-socle/F05-codes-locaux-ihm.md) (Haute) — Lien depuis la fiche utilisateur vers ses codes en attente
- [P1-L6-F06-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F06-testeur-connexion.md) (Haute) — Choix pool/client, identifiant/mot de passe, réponse réelle affichée
- [P1-L6-F06-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F06-testeur-connexion.md) (Haute) — Challenge MFA complétable dans le testeur
- [P1-L6-F06-T3](phase-1-mvp-drop-in/lot-6-ihm-socle/F06-testeur-connexion.md) (Haute) — Décodage id/access tokens : claims expliqués, cognito:groups mis en évidence, lien JWKS
- [P1-L6-F06-T4](phase-1-mvp-drop-in/lot-6-ihm-socle/F06-testeur-connexion.md) (Haute) — Erreurs traduites en phrases actionnables, __type AWS visible en détail
- [P1-L7-F04-T1](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F04-doc-demarrage-rapide.md) (Moyenne) — README : compose d'exemple, seed, endpoint, IHM /ui/, codes locaux
- [P1-L7-F04-T2](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F04-doc-demarrage-rapide.md) (Moyenne) — Limites assumées : local uniquement, SigV4 non vérifié, JWT valides jusqu'à expiration
- [P1-L7-F04-T3](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F04-doc-demarrage-rapide.md) (Moyenne) — Exemple d'intégration .env pour une application cliente
- [P2-L1-F01-T1](phase-2-administration-complete/lot-1-pools-et-clients-crud/F01-crud-user-pools.md) (Critique) — CreateUserPool avec politique de mot de passe, MFA, schéma d'attributs à la création
- [P2-L1-F01-T2](phase-2-administration-complete/lot-1-pools-et-clients-crud/F01-crud-user-pools.md) (Critique) — DescribeUserPool, UpdateUserPool, DeleteUserPool, ListUserPools avec pagination
- [P2-L1-F01-T3](phase-2-administration-complete/lot-1-pools-et-clients-crud/F01-crud-user-pools.md) (Critique) — Erreurs fidèles : pool inexistant → ResourceNotFoundException, jamais de 500
- [P2-L1-F01-T4](phase-2-administration-complete/lot-1-pools-et-clients-crud/F01-crud-user-pools.md) (Critique) — Tests CRUD complets et isolation entre pools créés par API
- [P2-L1-F02-T1](phase-2-administration-complete/lot-1-pools-et-clients-crud/F02-crud-clients.md) (Critique) — CreateUserPoolClient : secret optionnel affiché une fois, ExplicitAuthFlows, durées id/access/refresh
- [P2-L1-F02-T2](phase-2-administration-complete/lot-1-pools-et-clients-crud/F02-crud-clients.md) (Critique) — Describe/Update/Delete/ListUserPoolClients
- [P2-L1-F02-T3](phase-2-administration-complete/lot-1-pools-et-clients-crud/F02-crud-clients.md) (Critique) — Flux non autorisé refusé à la connexion comme le vrai service
- [P2-L1-F02-T4](phase-2-administration-complete/lot-1-pools-et-clients-crud/F02-crud-clients.md) (Critique) — Tests : client avec et sans secret, SecretHash, flux interdits
- [P2-L2-F02-T1](phase-2-administration-complete/lot-2-groupes/F02-membres-groupes.md) (Critique) — AdminAddUserToGroup, AdminRemoveUserFromGroup, ListUsersInGroup, AdminListGroupsForUser
- [P2-L2-F02-T2](phase-2-administration-complete/lot-2-groupes/F02-membres-groupes.md) (Critique) — Claim cognito:groups à jour dans id et access tokens après ajout/retrait
- [P2-L2-F02-T3](phase-2-administration-complete/lot-2-groupes/F02-membres-groupes.md) (Critique) — Tests : ajout super-admin → claim présent, retrait → claim absent aux nouveaux jetons
- [P2-L3-F01-T1](phase-2-administration-complete/lot-3-utilisateurs-admin/F01-admin-create-user.md) (Critique) — AdminCreateUser : attributs, mot de passe temporaire (FORCE_CHANGE_PASSWORD) ou permanent
- [P2-L3-F01-T2](phase-2-administration-complete/lot-3-utilisateurs-admin/F01-admin-create-user.md) (Critique) — Message d'invitation livré localement (logs/Mailpit/IHM), aucun envoi réel
- [P2-L3-F01-T3](phase-2-administration-complete/lot-3-utilisateurs-admin/F01-admin-create-user.md) (Critique) — Doublon et politique de mot de passe : erreurs fidèles
- [P2-L3-F01-T4](phase-2-administration-complete/lot-3-utilisateurs-admin/F01-admin-create-user.md) (Critique) — Tests création temporaire puis première connexion
- [P2-L4-F01-T1](phase-2-administration-complete/lot-4-auth-admin-et-srp/F01-admin-initiate-auth.md) (Critique) — AdminInitiateAuth ADMIN_USER_PASSWORD_AUTH et REFRESH_TOKEN_AUTH, SigV4 accepté non vérifié
- [P2-L4-F01-T2](phase-2-administration-complete/lot-4-auth-admin-et-srp/F01-admin-initiate-auth.md) (Critique) — AdminRespondToAuthChallenge : NEW_PASSWORD_REQUIRED, SOFTWARE_TOKEN_MFA
- [P2-L4-F01-T3](phase-2-administration-complete/lot-4-auth-admin-et-srp/F01-admin-initiate-auth.md) (Critique) — Mot de passe temporaire expiré : comportement fidèle figé par test
- [P2-L4-F01-T4](phase-2-administration-complete/lot-4-auth-admin-et-srp/F01-admin-initiate-auth.md) (Critique) — Tests parcours AdminCreateUser → connexion → nouveau mot de passe → jetons
- [P2-L6-F01-T1](phase-2-administration-complete/lot-6-conformite-phase-2/F01-script-aws-cli.md) (Critique) — Script CLI : create-user-pool, create-user-pool-client, groupes, admin-create-user, list-users
- [P2-L6-F01-T2](phase-2-administration-complete/lot-6-conformite-phase-2/F01-script-aws-cli.md) (Critique) — Même script sans --endpoint-url = script de production, aux identifiants près
- [P2-L6-F01-T3](phase-2-administration-complete/lot-6-conformite-phase-2/F01-script-aws-cli.md) (Critique) — Intégration du script en test e2e CI
- [P2-L1-F03-T1](phase-2-administration-complete/lot-1-pools-et-clients-crud/F03-config-mfa-politique-pool.md) (Haute) — GetUserPoolMfaConfig / SetUserPoolMfaConfig (OFF, OPTIONAL, ON)
- [P2-L1-F03-T2](phase-2-administration-complete/lot-1-pools-et-clients-crud/F03-config-mfa-politique-pool.md) (Haute) — Mise à jour de la politique de mot de passe via UpdateUserPool
- [P2-L1-F03-T3](phase-2-administration-complete/lot-1-pools-et-clients-crud/F03-config-mfa-politique-pool.md) (Haute) — Effet immédiat vérifié : challenge MFA, refus de mot de passe faible
- [P2-L1-F03-T4](phase-2-administration-complete/lot-1-pools-et-clients-crud/F03-config-mfa-politique-pool.md) (Haute) — Tests des transitions OFF→OPTIONAL→ON
- [P2-L2-F01-T1](phase-2-administration-complete/lot-2-groupes/F01-crud-groupes.md) (Haute) — CreateGroup, GetGroup, UpdateGroup, DeleteGroup, ListGroups
- [P2-L2-F01-T2](phase-2-administration-complete/lot-2-groupes/F01-crud-groupes.md) (Haute) — Précédence conservée et exposée, suppression sans casser les utilisateurs
- [P2-L2-F01-T3](phase-2-administration-complete/lot-2-groupes/F01-crud-groupes.md) (Haute) — Tests CRUD et erreurs groupe inexistant
- [P2-L3-F02-T1](phase-2-administration-complete/lot-3-utilisateurs-admin/F02-admin-gestion-utilisateur.md) (Haute) — AdminGetUser, AdminUpdateUserAttributes, AdminDeleteUser
- [P2-L3-F02-T2](phase-2-administration-complete/lot-3-utilisateurs-admin/F02-admin-gestion-utilisateur.md) (Haute) — AdminDisableUser/AdminEnableUser : connexion et refresh refusés quand désactivé, données lisibles
- [P2-L3-F02-T3](phase-2-administration-complete/lot-3-utilisateurs-admin/F02-admin-gestion-utilisateur.md) (Haute) — AdminConfirmSignUp sans code
- [P2-L3-F02-T4](phase-2-administration-complete/lot-3-utilisateurs-admin/F02-admin-gestion-utilisateur.md) (Haute) — Tests de chaque transition et de ses effets sur la connexion
- [P2-L3-F03-T1](phase-2-administration-complete/lot-3-utilisateurs-admin/F03-admin-mots-de-passe.md) (Haute) — AdminSetUserPassword permanent ou temporaire, politique appliquée
- [P2-L3-F03-T2](phase-2-administration-complete/lot-3-utilisateurs-admin/F03-admin-mots-de-passe.md) (Haute) — AdminResetUserPassword : statut RESET_REQUIRED, code de reset livré localement
- [P2-L3-F03-T3](phase-2-administration-complete/lot-3-utilisateurs-admin/F03-admin-mots-de-passe.md) (Haute) — Refresh tokens révoqués aux changements sensibles, comportement testé
- [P2-L3-F04-T1](phase-2-administration-complete/lot-3-utilisateurs-admin/F04-list-users.md) (Haute) — ListUsers : Limit, PaginationToken, filtres email/username/status documentés
- [P2-L3-F04-T2](phase-2-administration-complete/lot-3-utilisateurs-admin/F04-list-users.md) (Haute) — Résultats stables et triés, pagination sans doublon ni oubli
- [P2-L3-F04-T3](phase-2-administration-complete/lot-3-utilisateurs-admin/F04-list-users.md) (Haute) — Tests sur un pool seedé de plusieurs dizaines d'utilisateurs
- [P2-L3-F04-T4](phase-2-administration-complete/lot-3-utilisateurs-admin/F04-list-users.md) (Haute) — Cohérence ListUsers et ListUsersInGroup sur le même jeu de données
- [P2-L4-F02-T1](phase-2-administration-complete/lot-4-auth-admin-et-srp/F02-user-srp-auth.md) (Haute) — InitiateAuth USER_SRP_AUTH : paramètres SRP du pool, challenge PASSWORD_VERIFIER
- [P2-L4-F02-T2](phase-2-administration-complete/lot-4-auth-admin-et-srp/F02-user-srp-auth.md) (Haute) — Vérification de la preuve SRP, enchaînement MFA si requis
- [P2-L4-F02-T3](phase-2-administration-complete/lot-4-auth-admin-et-srp/F02-user-srp-auth.md) (Haute) — SecretHash et flux client ALLOW_USER_SRP_AUTH respectés
- [P2-L4-F02-T4](phase-2-administration-complete/lot-4-auth-admin-et-srp/F02-user-srp-auth.md) (Haute) — Test avec un client SRP réel (Amplify ou équivalent)
- [P2-L4-F02-T5](phase-2-administration-complete/lot-4-auth-admin-et-srp/F02-user-srp-auth.md) (Haute) — Paramètres SRP propres à chaque pool, isolation vérifiée entre pools
- [P2-L5-F01-T1](phase-2-administration-complete/lot-5-ihm-complete/F01-ihm-crud-pools-clients.md) (Haute) — Création de pool guidée : politique de mot de passe et MFA en langage humain
- [P2-L5-F01-T2](phase-2-administration-complete/lot-5-ihm-complete/F01-ihm-crud-pools-clients.md) (Haute) — Création d'application : secret affiché une fois avec copier, flux en cases libellées humainement, durées de jetons
- [P2-L5-F01-T3](phase-2-administration-complete/lot-5-ihm-complete/F01-ihm-crud-pools-clients.md) (Haute) — Suppression de pool avec nom à retaper, erreurs traduites en phrases actionnables
- [P2-L5-F01-T4](phase-2-administration-complete/lot-5-ihm-complete/F01-ihm-crud-pools-clients.md) (Haute) — Tests d'IHM des parcours de création et suppression
- [P2-L5-F02-T1](phase-2-administration-complete/lot-5-ihm-complete/F02-ihm-crud-utilisateurs-groupes.md) (Haute) — Création d'utilisateur temporaire/permanent, fiche attributs éditables, groupes, MFA
- [P2-L5-F02-T2](phase-2-administration-complete/lot-5-ihm-complete/F02-ihm-crud-utilisateurs-groupes.md) (Haute) — Actions : confirmer, activer/désactiver, réinitialiser, déconnecter partout, supprimer
- [P2-L5-F02-T3](phase-2-administration-complete/lot-5-ihm-complete/F02-ihm-crud-utilisateurs-groupes.md) (Haute) — Groupes : création, précédence, membres depuis le groupe ou la fiche utilisateur
- [P2-L5-F02-T4](phase-2-administration-complete/lot-5-ihm-complete/F02-ihm-crud-utilisateurs-groupes.md) (Haute) — Tests d'IHM des actions destructives et de leurs confirmations
- [P2-L5-F02-T5](phase-2-administration-complete/lot-5-ihm-complete/F02-ihm-crud-utilisateurs-groupes.md) (Haute) — Export CSV des utilisateurs filtrés depuis l'IHM
- [P2-L6-F02-T1](phase-2-administration-complete/lot-6-conformite-phase-2/F02-compat-amplify-srp.md) (Haute) — Application de test Amplify : inscription, confirmation, connexion SRP, MFA TOTP
- [P2-L6-F02-T2](phase-2-administration-complete/lot-6-conformite-phase-2/F02-compat-amplify-srp.md) (Haute) — Écarts éventuels consignés et corrigés ou documentés dans SPEC-11
- [P2-L4-F03-T1](phase-2-administration-complete/lot-4-auth-admin-et-srp/F03-admin-signout-mfa.md) (Moyenne) — AdminUserGlobalSignOut révoque tous les refresh de l'utilisateur
- [P2-L4-F03-T2](phase-2-administration-complete/lot-4-auth-admin-et-srp/F03-admin-signout-mfa.md) (Moyenne) — AdminSetUserMFAPreference active/désactive le TOTP d'un utilisateur
- [P2-L4-F03-T3](phase-2-administration-complete/lot-4-auth-admin-et-srp/F03-admin-signout-mfa.md) (Moyenne) — Effets vérifiés à la connexion suivante et dans GetUser
- [P2-L5-F03-T1](phase-2-administration-complete/lot-5-ihm-complete/F03-ihm-seed-reglages.md) (Moyenne) — État du seed appliqué au démarrage, export de l'état courant en YAML réutilisable
- [P2-L5-F03-T2](phase-2-administration-complete/lot-5-ihm-complete/F03-ihm-seed-reglages.md) (Moyenne) — Réglages : livraison des codes, endpoints dev, version, réinitialisation complète confirmée fortement
- [P2-L5-F03-T3](phase-2-administration-complete/lot-5-ihm-complete/F03-ihm-seed-reglages.md) (Moyenne) — Export vérifié en le réimportant comme seed sur base vierge
- [P2-L5-F04-T1](phase-2-administration-complete/lot-5-ihm-complete/F04-ihm-aide-i18n.md) (Moyenne) — Aide courte sur SecretHash, challenges, JWKS, précédence des groupes, flux autorisés
- [P2-L5-F04-T2](phase-2-administration-complete/lot-5-ihm-complete/F04-ihm-aide-i18n.md) (Moyenne) — Traduction anglaise complète de l'IHM, bascule FR/EN persistée
- [P2-L5-F04-T3](phase-2-administration-complete/lot-5-ihm-complete/F04-ihm-aide-i18n.md) (Moyenne) — Relecture des libellés humains avec Nicolas
- [P2-L6-F03-T1](phase-2-administration-complete/lot-6-conformite-phase-2/F03-matrice-doc-phase-2.md) (Moyenne) — Matrice SPEC-11 mise à jour opération par opération avec leurs tests
- [P2-L6-F03-T2](phase-2-administration-complete/lot-6-conformite-phase-2/F03-matrice-doc-phase-2.md) (Moyenne) — Guide d'administration locale (CLI + IHM) dans la documentation
- [P3-L1-F01-T1](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F01-update-verify-attributs.md) (Haute) — UpdateUserAttributes, DeleteUserAttributes avec jeton d'accès
- [P3-L1-F01-T2](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F01-update-verify-attributs.md) (Haute) — GetUserAttributeVerificationCode, VerifyUserAttribute, email_verified/phone_number_verified à jour
- [P3-L1-F01-T3](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F01-update-verify-attributs.md) (Haute) — Attributs en lecture seule ou inconnus : erreurs fidèles
- [P3-L1-F01-T4](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F01-update-verify-attributs.md) (Haute) — Tests modification, vérification par code local, claims des nouveaux jetons
- [P3-L4-F01-T1](phase-3-fidelite-etendue/lot-4-robustesse/F01-limites-debit-erreurs.md) (Haute) — Limites configurables : connexions, renvois de codes, inscriptions, par utilisateur et par IP locale
- [P3-L4-F01-T2](phase-3-fidelite-etendue/lot-4-robustesse/F01-limites-debit-erreurs.md) (Haute) — Erreurs restantes de la liste EX-01-3 couvertes par tests dédiés
- [P3-L4-F01-T3](phase-3-fidelite-etendue/lot-4-robustesse/F01-limites-debit-erreurs.md) (Haute) — Désactivation complète pour les tests de charge locaux
- [P3-L1-F02-T1](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F02-attributs-personnalises.md) (Moyenne) — AddCustomAttributes : types, mutabilité, contraintes de longueur
- [P3-L1-F02-T2](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F02-attributs-personnalises.md) (Moyenne) — Attributs custom:* à l'inscription, dans GetUser et les claims
- [P3-L1-F02-T3](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F02-attributs-personnalises.md) (Moyenne) — Tests schéma, valeurs invalides, attribut non déclaré refusé
- [P3-L1-F03-T1](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F03-alias-enumeration.md) (Moyenne) — Alias email/téléphone comme identifiants de connexion selon configuration du pool
- [P3-L1-F03-T2](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F03-alias-enumeration.md) (Moyenne) — PreventUserExistenceErrors : réponses indistinguables sur connexion et mot de passe oublié
- [P3-L1-F03-T3](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F03-alias-enumeration.md) (Moyenne) — Tests des deux modes, activé et désactivé
- [P3-L2-F01-T1](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F01-sms-mfa-simule.md) (Moyenne) — Challenge SMS_MFA à la connexion, code dans logs/Mailpit/IHM
- [P3-L2-F01-T2](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F01-sms-mfa-simule.md) (Moyenne) — Choix du facteur quand TOTP et SMS coexistent (SELECT_MFA_TYPE)
- [P3-L2-F01-T3](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F01-sms-mfa-simule.md) (Moyenne) — SetUserMFAPreference étendu au SMS, GetUser cohérent
- [P3-L2-F01-T4](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F01-sms-mfa-simule.md) (Moyenne) — Tests connexion SMS, mauvais code, préférence de facteur
- [P3-L2-F02-T1](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F02-refresh-rotation.md) (Moyenne) — GetTokensFromRefreshToken avec client et SecretHash
- [P3-L2-F02-T2](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F02-refresh-rotation.md) (Moyenne) — Rotation du refresh token configurable par client, ancien token invalidé
- [P3-L2-F02-T3](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F02-refresh-rotation.md) (Moyenne) — Tests rotation activée/désactivée, réutilisation d'un ancien token refusée
- [P3-L2-F03-T1](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F03-appareils.md) (Moyenne) — ConfirmDevice, GetDevice, ListDevices, UpdateDeviceStatus, ForgetDevice
- [P3-L2-F03-T2](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F03-appareils.md) (Moyenne) — Challenge d'appareil à la connexion quand le pool l'active
- [P3-L2-F03-T3](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F03-appareils.md) (Moyenne) — AdminListDevices, AdminForgetDevice, AdminUpdateDeviceStatus
- [P3-L2-F03-T4](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F03-appareils.md) (Moyenne) — Tests appareil confirmé, oublié, MFA contourné puis réexigé
- [P3-L3-F01-T1](phase-3-fidelite-etendue/lot-3-admin-etendu/F01-import-csv.md) (Moyenne) — GetCSVHeader selon le schéma du pool
- [P3-L3-F01-T2](phase-3-fidelite-etendue/lot-3-admin-etendu/F01-import-csv.md) (Moyenne) — Create/Describe/Start/Stop/ListUserImportJobs avec rapport d'erreurs par ligne
- [P3-L3-F01-T3](phase-3-fidelite-etendue/lot-3-admin-etendu/F01-import-csv.md) (Moyenne) — Utilisateurs importés en FORCE_CHANGE_PASSWORD, invitation locale
- [P3-L3-F01-T4](phase-3-fidelite-etendue/lot-3-admin-etendu/F01-import-csv.md) (Moyenne) — Tests import valide, lignes invalides, job arrêté
- [P3-L3-F01-T5](phase-3-fidelite-etendue/lot-3-admin-etendu/F01-import-csv.md) (Moyenne) — Reprise propre après redémarrage pendant un job d'import
- [P3-L3-F03-T1](phase-3-fidelite-etendue/lot-3-admin-etendu/F03-domaines-resource-servers.md) (Moyenne) — Create/Describe/Update/DeleteUserPoolDomain en simulation locale documentée
- [P3-L3-F03-T2](phase-3-fidelite-etendue/lot-3-admin-etendu/F03-domaines-resource-servers.md) (Moyenne) — Resource servers et scopes personnalisés dans les access tokens
- [P3-L3-F03-T3](phase-3-fidelite-etendue/lot-3-admin-etendu/F03-domaines-resource-servers.md) (Moyenne) — Identity providers CRUD simulé, aucun appel externe
- [P3-L3-F03-T4](phase-3-fidelite-etendue/lot-3-admin-etendu/F03-domaines-resource-servers.md) (Moyenne) — Tests CRUD et scopes dans les jetons
- [P3-L4-F02-T1](phase-3-fidelite-etendue/lot-4-robustesse/F02-pagination-filtres-messages.md) (Moyenne) — Pagination et filtres exhaustifs sur ListUsers, ListGroups, ListUserPools, clients
- [P3-L4-F02-T2](phase-3-fidelite-etendue/lot-4-robustesse/F02-pagination-filtres-messages.md) (Moyenne) — Relecture des messages d'erreur contre le comportement AWS documenté, écarts assumés listés
- [P3-L4-F02-T3](phase-3-fidelite-etendue/lot-4-robustesse/F02-pagination-filtres-messages.md) (Moyenne) — Tests de pagination sur gros volumes seedés
- [P3-L4-F03-T1](phase-3-fidelite-etendue/lot-4-robustesse/F03-charge-fuzz.md) (Moyenne) — Test de charge local : connexions et refresh en parallèle, latences mesurées
- [P3-L4-F03-T2](phase-3-fidelite-etendue/lot-4-robustesse/F03-charge-fuzz.md) (Moyenne) — Fuzz des corps JSON et en-têtes : aucune panique, erreurs propres
- [P3-L4-F03-T3](phase-3-fidelite-etendue/lot-4-robustesse/F03-charge-fuzz.md) (Moyenne) — Argon2id et RSA ne bloquent pas les autres requêtes (concurrence vérifiée)
- [P3-L4-F04-T1](phase-3-fidelite-etendue/lot-4-robustesse/F04-ihm-phase-3.md) (Moyenne) — Édition des attributs custom:* et du schéma du pool
- [P3-L4-F04-T2](phase-3-fidelite-etendue/lot-4-robustesse/F04-ihm-phase-3.md) (Moyenne) — Import CSV guidé avec rapport d'erreurs lisible
- [P3-L4-F04-T3](phase-3-fidelite-etendue/lot-4-robustesse/F04-ihm-phase-3.md) (Moyenne) — Tags et appareils visibles sur les fiches pool/utilisateur
- [P3-L3-F02-T1](phase-3-fidelite-etendue/lot-3-admin-etendu/F02-tags.md) (Basse) — TagResource, UntagResource, ListTagsForResource sur l'ARN local du pool
- [P3-L3-F02-T2](phase-3-fidelite-etendue/lot-3-admin-etendu/F02-tags.md) (Basse) — Tags visibles dans DescribeUserPool et l'IHM
- [P3-L3-F02-T3](phase-3-fidelite-etendue/lot-3-admin-etendu/F02-tags.md) (Basse) — Tests ajout, retrait, pool inexistant
- [P3-L3-F04-T1](phase-3-fidelite-etendue/lot-3-admin-etendu/F04-admin-attributs-appareils.md) (Basse) — AdminDeleteUserAttributes avec effets sur les claims
- [P3-L3-F04-T2](phase-3-fidelite-etendue/lot-3-admin-etendu/F04-admin-attributs-appareils.md) (Basse) — AdminGetDevice, AdminListDevices, AdminForgetDevice, AdminUpdateDeviceStatus
- [P3-L3-F04-T3](phase-3-fidelite-etendue/lot-3-admin-etendu/F04-admin-attributs-appareils.md) (Basse) — Tests de cohérence avec les opérations client équivalentes
- [P4-L1-F01-T1](phase-4-extensions/lot-1-hosted-ui-oidc/F01-pages-hebergees.md) (Moyenne) — Domaine local du pool et pages login/signup/mot de passe oublié en Vue 3
- [P4-L1-F01-T2](phase-4-extensions/lot-1-hosted-ui-oidc/F01-pages-hebergees.md) (Moyenne) — Personnalisation minimale : nom, logo, couleurs du pool
- [P4-L1-F01-T3](phase-4-extensions/lot-1-hosted-ui-oidc/F01-pages-hebergees.md) (Moyenne) — Parcours hébergé complet avec MFA TOTP
- [P4-L1-F02-T1](phase-4-extensions/lot-1-hosted-ui-oidc/F02-oauth2-oidc.md) (Moyenne) — Endpoints /oauth2/authorize, /oauth2/token, /oauth2/userInfo, /logout, découverte OIDC
- [P4-L1-F02-T2](phase-4-extensions/lot-1-hosted-ui-oidc/F02-oauth2-oidc.md) (Moyenne) — Authorization code + PKCE, clients publics et confidentiels, scopes et resource servers
- [P4-L1-F02-T3](phase-4-extensions/lot-1-hosted-ui-oidc/F02-oauth2-oidc.md) (Moyenne) — Tests avec une bibliothèque OIDC cliente standard
- [P4-L1-F02-T4](phase-4-extensions/lot-1-hosted-ui-oidc/F02-oauth2-oidc.md) (Moyenne) — Refresh token OAuth : émission, rotation et révocation testées
- [P4-L2-F01-T1](phase-4-extensions/lot-2-federation-simulee/F01-idp-oidc-simule.md) (Moyenne) — IdP OIDC local avec utilisateurs de test configurables
- [P4-L2-F01-T2](phase-4-extensions/lot-2-federation-simulee/F01-idp-oidc-simule.md) (Moyenne) — Connexion fédérée vers un pool : création/liaison automatique selon règles du pool
- [P4-L2-F01-T3](phase-4-extensions/lot-2-federation-simulee/F01-idp-oidc-simule.md) (Moyenne) — Claims mappés vers les attributs du pool
- [P4-L3-F01-T1](phase-4-extensions/lot-3-triggers-webhooks/F01-webhooks-cycle-vie.md) (Moyenne) — Configuration des webhooks par pool, payloads au format des triggers Cognito
- [P4-L3-F01-T2](phase-4-extensions/lot-3-triggers-webhooks/F01-webhooks-cycle-vie.md) (Moyenne) — Pre-signup pouvant refuser ou auto-confirmer, post-confirmation, pre/post-authentication
- [P4-L3-F01-T3](phase-4-extensions/lot-3-triggers-webhooks/F01-webhooks-cycle-vie.md) (Moyenne) — Timeouts et erreurs de webhook : comportement documenté et testé
- [P4-L4-F01-T1](phase-4-extensions/lot-4-identity-pools-simules/F01-getid-openid.md) (Moyenne) — Identity pools locaux configurables, GetId avec logins (jeton du clone)
- [P4-L4-F01-T2](phase-4-extensions/lot-4-identity-pools-simules/F01-getid-openid.md) (Moyenne) — GetOpenIdToken signé et vérifiable localement
- [P4-L4-F01-T3](phase-4-extensions/lot-4-identity-pools-simules/F01-getid-openid.md) (Moyenne) — Identités invitées configurables
- [P4-L5-F01-T1](phase-4-extensions/lot-5-passwordless-webauthn/F01-otp-email-sms.md) (Moyenne) — InitiateAuth USER_AUTH avec EMAIL_OTP/SMS_OTP, codes livrés localement
- [P4-L5-F01-T2](phase-4-extensions/lot-5-passwordless-webauthn/F01-otp-email-sms.md) (Moyenne) — Choix du facteur SELECT_CHALLENGE et préférences utilisateur
- [P4-L5-F01-T3](phase-4-extensions/lot-5-passwordless-webauthn/F01-otp-email-sms.md) (Moyenne) — Tests parcours complet et codes expirés
- [P4-L5-F02-T1](phase-4-extensions/lot-5-passwordless-webauthn/F02-webauthn-passkeys.md) (Moyenne) — Start/CompleteWebAuthnRegistration, List/DeleteWebAuthnCredential
- [P4-L5-F02-T2](phase-4-extensions/lot-5-passwordless-webauthn/F02-webauthn-passkeys.md) (Moyenne) — Challenge WEB_AUTHN à la connexion, vérification des assertions
- [P4-L5-F02-T3](phase-4-extensions/lot-5-passwordless-webauthn/F02-webauthn-passkeys.md) (Moyenne) — Tests avec authentificateur virtuel, IHM de gestion des clés
- [P4-L1-F03-T1](phase-4-extensions/lot-1-hosted-ui-oidc/F03-clients-oauth-scopes.md) (Basse) — Callback/logout URLs validées strictement, erreurs OAuth fidèles
- [P4-L1-F03-T2](phase-4-extensions/lot-1-hosted-ui-oidc/F03-clients-oauth-scopes.md) (Basse) — Scopes personnalisés des resource servers dans les jetons
- [P4-L1-F03-T3](phase-4-extensions/lot-1-hosted-ui-oidc/F03-clients-oauth-scopes.md) (Basse) — Écran de consentement local désactivable pour les tests
- [P4-L2-F02-T1](phase-4-extensions/lot-2-federation-simulee/F02-liaison-comptes.md) (Basse) — Liaison d'une identité externe à un utilisateur existant
- [P4-L2-F02-T2](phase-4-extensions/lot-2-federation-simulee/F02-liaison-comptes.md) (Basse) — Déliaison et effets sur les connexions suivantes
- [P4-L2-F02-T3](phase-4-extensions/lot-2-federation-simulee/F02-liaison-comptes.md) (Basse) — Tests liaison, conflit d'email, déliaison
- [P4-L2-F03-T1](phase-4-extensions/lot-2-federation-simulee/F03-saml-simule.md) (Basse) — Métadonnées SAML locales et réponse d'authentification simulée
- [P4-L2-F03-T2](phase-4-extensions/lot-2-federation-simulee/F03-saml-simule.md) (Basse) — Mapping d'attributs SAML vers le pool
- [P4-L2-F03-T3](phase-4-extensions/lot-2-federation-simulee/F03-saml-simule.md) (Basse) — Documentation explicite des limites de la simulation
- [P4-L3-F02-T1](phase-4-extensions/lot-3-triggers-webhooks/F02-custom-challenge.md) (Basse) — InitiateAuth CUSTOM_AUTH et enchaînement de challenges piloté par webhook
- [P4-L3-F02-T2](phase-4-extensions/lot-3-triggers-webhooks/F02-custom-challenge.md) (Basse) — Sessions de challenge réutilisées, limite de rounds
- [P4-L3-F02-T3](phase-4-extensions/lot-3-triggers-webhooks/F02-custom-challenge.md) (Basse) — Exemple de challenge question/réponse fourni et testé
- [P4-L3-F03-T1](phase-4-extensions/lot-3-triggers-webhooks/F03-custom-message-migration.md) (Basse) — Webhook CustomMessage pour les codes de confirmation/reset
- [P4-L3-F03-T2](phase-4-extensions/lot-3-triggers-webhooks/F03-custom-message-migration.md) (Basse) — Webhook UserMigration : mot de passe vérifié à l'extérieur puis compte créé localement
- [P4-L3-F03-T3](phase-4-extensions/lot-3-triggers-webhooks/F03-custom-message-migration.md) (Basse) — Tests migration réussie, refusée, utilisateur déjà présent
- [P4-L4-F02-T1](phase-4-extensions/lot-4-identity-pools-simules/F02-credentials-temporaires.md) (Basse) — Credentials temporaires locaux avec expiration, jamais acceptés par AWS
- [P4-L4-F02-T2](phase-4-extensions/lot-4-identity-pools-simules/F02-credentials-temporaires.md) (Basse) — Rôles simulés selon groupes/claims du jeton
- [P4-L4-F02-T3](phase-4-extensions/lot-4-identity-pools-simules/F02-credentials-temporaires.md) (Basse) — Documentation explicite du caractère factice
- [P4-L4-F03-T1](phase-4-extensions/lot-4-identity-pools-simules/F03-roles-simules.md) (Basse) — Règles de mapping groupe/claim → rôle, visibles dans l'IHM
- [P4-L4-F03-T2](phase-4-extensions/lot-4-identity-pools-simules/F03-roles-simules.md) (Basse) — Tests de résolution de rôle par utilisateur et par groupe
- [P4-L5-F03-T1](phase-4-extensions/lot-5-passwordless-webauthn/F03-facteurs-choix.md) (Basse) — GetUserAuthFactors reflétant les facteurs enrôlés
- [P4-L5-F03-T2](phase-4-extensions/lot-5-passwordless-webauthn/F03-facteurs-choix.md) (Basse) — Préférences de connexion par utilisateur, visibles dans l'IHM
- [P4-L5-F03-T3](phase-4-extensions/lot-5-passwordless-webauthn/F03-facteurs-choix.md) (Basse) — Tests de cohérence après enrôlement/retrait de chaque facteur
- [P6-L1-F01-T1](phase-6-release-1-0/lot-1-packaging/F01-binaires-multiplateformes.md) (Haute) — scripts/release.sh : 5 plateformes, CGO désactivé, IHM embarquée, -trimpath, version injectée
- [P6-L1-F01-T2](phase-6-release-1-0/lot-1-packaging/F01-binaires-multiplateformes.md) (Haute) — Archives reproductibles tar.gz/zip avec README, LICENSE, CHANGELOG, seed d'exemple
- [P6-L1-F01-T3](phase-6-release-1-0/lot-1-packaging/F01-binaires-multiplateformes.md) (Haute) — Checksums SHA256 et SBOM CycloneDX des modules Go, tailles mesurées
- [P6-L1-F01-T4](phase-6-release-1-0/lot-1-packaging/F01-binaires-multiplateformes.md) (Haute) — Exécution réelle : artefacts vérifiés (file, checksums, binaire linux /healthz 1.0.0 + /ui/), dist/ nettoyé
- [P6-L1-F02-T1](phase-6-release-1-0/lot-1-packaging/F02-changelog-notes.md) (Haute) — VERSION 1.0.0 et CHANGELOG.md Keep a Changelog avec limites connues
- [P6-L1-F02-T2](phase-6-release-1-0/lot-1-packaging/F02-changelog-notes.md) (Haute) — docs/release-1.0.0.md : notes prêtes à coller, démarrage en 1 minute
- [P6-L2-F01-T1](phase-6-release-1-0/lot-2-publication/F01-workflow-release.md) (Haute) — ci/release.yml prêt à copier : tag v* → tests, artefacts, release GitHub, image GHCR multi-arch
- [P6-L2-F01-T2](phase-6-release-1-0/lot-2-publication/F01-workflow-release.md) (Haute) — Copie de ci/release.yml dans .github/workflows/ par Nicolas (permission workflows absente du connecteur)
- [P6-L2-F01-T3](phase-6-release-1-0/lot-2-publication/F01-workflow-release.md) (Haute) — Tag v1.0.0 et publication de la release par Nicolas
- [P6-L3-F01-T1](phase-6-release-1-0/lot-3-durcissement-docs/F01-durcissement-docs.md) (Moyenne) — Audit des défauts : dev codes/reset off, UI token, rate limit, logs sans secrets
- [P6-L3-F01-T2](phase-6-release-1-0/lot-3-durcissement-docs/F01-durcissement-docs.md) (Moyenne) — En-têtes de sécurité sur toutes les réponses, test de régression
- [P6-L3-F01-T3](phase-6-release-1-0/lot-3-durcissement-docs/F01-durcissement-docs.md) (Moyenne) — gognito -version et --help propres
- [P6-L3-F01-T4](phase-6-release-1-0/lot-3-durcissement-docs/F01-durcissement-docs.md) (Moyenne) — README installation (binaire, Docker, source), SECURITY.md, CONTRIBUTING.md
- [P7-L1-F01-T1](phase-7-mcp-et-webmcp/lot-1-serveur-mcp/F01-catalogue-et-mcp-http.md) (Critique) — Catalogue outils.go : définitions, schémas JSON, annotations honnêtes, routage vers l'API interne + exécuteurs spéciaux
- [P7-L1-F01-T2](phase-7-mcp-et-webmcp/lot-1-serveur-mcp/F01-catalogue-et-mcp-http.md) (Critique) — JSON-RPC 2.0 : initialize négociée, notifications 202, ping, tools/list, tools/call, erreurs -32601/-32602 et isError métier
- [P7-L1-F01-T3](phase-7-mcp-et-webmcp/lot-1-serveur-mcp/F01-catalogue-et-mcp-http.md) (Critique) — Tests Go protocole + parité catalogue MCP = WebMCP
- [P7-L1-F02-T1](phase-7-mcp-et-webmcp/lot-1-serveur-mcp/F02-stdio-et-securite.md) (Critique) — gognito -mcp : JSON-RPC par ligne sur stdin/stdout, logs sur stderr, seed et base comme le mode HTTP
- [P7-L1-F02-T2](phase-7-mcp-et-webmcp/lot-1-serveur-mcp/F02-stdio-et-securite.md) (Haute) — COGNITO_LOCAL_UI_TOKEN exigé sur POST /mcp si configuré (Bearer ou X-Gognito-UI-Token), COGNITO_LOCAL_MCP=off coupe l'endpoint
- [P7-L1-F02-T3](phase-7-mcp-et-webmcp/lot-1-serveur-mcp/F02-stdio-et-securite.md) (Haute) — Tests Go stdio par pipe et auth jeton
- [P7-L2-F01-T1](phase-7-mcp-et-webmcp/lot-2-outils-webmcp/F01-enregistrement-webmcp.md) (Critique) — GET /_ui/api/outils + POST /_ui/api/outils/{nom} : catalogue et exécution partagés avec MCP
- [P7-L2-F01-T2](phase-7-mcp-et-webmcp/lot-2-outils-webmcp/F01-enregistrement-webmcp.md) (Critique) — web/src/webmcp.ts : provideContext/registerTool, repli navigator.modelContext, absence gracieuse, annotations readOnly/consequential, rafraîchissement IHM
- [P7-L2-F01-T3](phase-7-mcp-et-webmcp/lot-2-outils-webmcp/F01-enregistrement-webmcp.md) (Haute) — Tests Vitest : enregistrement mocké, replis, absence, exécution + rafraîchissement
- [P7-L3-F02-T1](phase-7-mcp-et-webmcp/lot-3-docs-et-preuves/F02-preuves.md) (Critique) — Binaire réel seedé : appels MCP HTTP (état, création annuaire, utilisateurs) et pipe stdio JSON-RPC
- [P7-L3-F02-T2](phase-7-mcp-et-webmcp/lot-3-docs-et-preuves/F02-preuves.md) (Haute) — Vérification WebMCP réelle via le pont Chrome headless sur l'IHM locale (list + appel lecture), ou limite documentée précisément
- [P7-L3-F02-T3](phase-7-mcp-et-webmcp/lot-3-docs-et-preuves/F02-preuves.md) (Critique) — bash scripts/test.sh vert, VERSION 1.1.0, placeholder web/dist restauré, aucun artefact
- [P7-L3-F01-T1](phase-7-mcp-et-webmcp/lot-3-docs-et-preuves/F01-docs.md) (Haute) — SPEC-14 + ADR-0014 avec diagrammes Mermaid, index specs/ADR/docs à jour
- [P7-L3-F01-T2](phase-7-mcp-et-webmcp/lot-3-docs-et-preuves/F01-docs.md) (Haute) — docs/guide-mcp-webmcp.md (config stdio/HTTP, exemples curl, flags Chrome WebMCP), README et CHANGELOG
- [P8-L1-F01-T1](phase-8-ameliorations-console/lot-1-testeur/F01-enrolement-totp-testeur.md) (Haute) — Endpoints testeur d'enrôlement (`/_ui/api/testeur/enrolement` + `/valider`, session MFA_SETUP ou access token volontaire) et outils MCP/WebMCP correspondants
- [P8-L1-F01-T2](phase-8-ameliorations-console/lot-1-testeur/F01-enrolement-totp-testeur.md) (Haute) — Écran d'enrôlement du testeur : QR code otpauth (uqr, SVG local), secret copiable, code à 6 chiffres, erreur sans perte du secret/session, libellés FR/EN ; bouton d'activation volontaire après connexion si MFA optionnel
- [P8-L1-F01-T3](phase-8-ameliorations-console/lot-1-testeur/F01-enrolement-totp-testeur.md) (Haute) — Tests Go (flux MFA_SETUP complet + volontaire OPTIONAL) et Vitest (parcours mocké, code faux puis jetons)
- [P8-L1-F01-T4](phase-8-ameliorations-console/lot-1-testeur/F01-enrolement-totp-testeur.md) (Haute) — Guide d'administration pas à pas « Activer la double authentification », CHANGELOG
