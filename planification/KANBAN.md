# Kanban — clone de Cognito en Go

**Global : 137/311 tâches terminées · 0 en cours · 26/83 fonctionnalités terminées**

Généré par `scripts/kanban.py` depuis les fichiers de fonctionnalités — ne pas éditer à la main.

## Phase 0 — Cadrage et fondations

26/28 tâches terminées · 0 en cours · 5/7 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
    P0-L2-F02[P0-L2-F02 · Critique · Squelette Vue 3 embarqué via go:embed · 4 tâches]
    P0-L1-F03[P0-L1-F03 · Haute · Maquette de l'IHM Vue 3 · 5 tâches]
  done[Terminé]
    P0-L1-F01[P0-L1-F01 · Critique · Validation des décisions ouvertes · 4 tâches]
    P0-L1-F02[P0-L1-F02 · Critique · Dépôt Git et conventions de travail · 4 tâches]
    P0-L2-F01[P0-L2-F01 · Critique · Squelette Go du binaire unique · 4 tâches]
    P0-L2-F03[P0-L2-F03 · Haute · CI build, tests et image Docker · 4 tâches]
    P0-L2-F04[P0-L2-F04 · Moyenne · Scripts de développement · 3 tâches]
```

## Phase 1 — MVP drop-in

111/123 tâches terminées · 0 en cours · 21/28 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
    P1-L7-F03[P1-L7-F03 · Critique · Acceptation ArduinoBlock Studio sans mode dev · 4 tâches]
  doing[En cours]
    P1-L4-F02[P1-L4-F02 · Critique · JWT RS256, claims Cognito et JWKS · 6 tâches]
    P1-L7-F01[P1-L7-F01 · Critique · Image Docker scratch et compose d'exemple · 5 tâches]
    P1-L7-F02[P1-L7-F02 · Critique · Tests de conformité du MVP · 4 tâches]
    P1-L6-F02[P1-L6-F02 · Haute · Shell IHM et design system · 5 tâches]
    P1-L6-F04[P1-L6-F04 · Haute · Consultation pools, applications, groupes, utilisateurs · 4 tâches]
    P1-L6-F05[P1-L6-F05 · Haute · Codes et messages locaux dans l'IHM · 3 tâches]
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
    P1-L4-F03[P1-L4-F03 · Critique · Refresh tokens, REFRESH_TOKEN_AUTH, révocation · 5 tâches]
    P1-L4-F04[P1-L4-F04 · Critique · Sessions de challenge opaques · 4 tâches]
    P1-L5-F01[P1-L5-F01 · Critique · AssociateSoftwareToken et VerifySoftwareToken · 4 tâches]
    P1-L5-F03[P1-L5-F03 · Critique · Challenges SOFTWARE_TOKEN_MFA et MFA_SETUP · 4 tâches]
    P1-L6-F01[P1-L6-F01 · Critique · API interne /_ui/api et garde-fous · 4 tâches]
    P1-L2-F03[P1-L2-F03 · Haute · Livraison locale : logs, Mailpit, /_dev/codes · 5 tâches]
    P1-L3-F03[P1-L3-F03 · Haute · GetUser et DeleteUser · 4 tâches]
    P1-L5-F02[P1-L5-F02 · Haute · SetUserMFAPreference et état MFA dans GetUser · 4 tâches]
    P1-L6-F03[P1-L6-F03 · Haute · Vue d'ensemble et configuration à copier · 3 tâches]
    P1-L6-F06[P1-L6-F06 · Haute · Testeur de connexion et décodage JWT · 4 tâches]
    P1-L7-F04[P1-L7-F04 · Moyenne · Documentation de démarrage rapide et limites · 3 tâches]
```

## Phase 2 — Administration complète

0/67 tâches terminées · 0 en cours · 0/19 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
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
  doing[En cours]
  done[Terminé]
```

## Phase 3 — Fidélité étendue

0/48 tâches terminées · 0 en cours · 0/14 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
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
  doing[En cours]
  done[Terminé]
```

## Phase 4 — Extensions

0/45 tâches terminées · 0 en cours · 0/15 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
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
  doing[En cours]
  done[Terminé]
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
- [P0-L2-F02-T2](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F02-squelette-vue-embed.md) (Critique) — Brancher go:embed sur web/dist, service /ui/ avec fallback SPA et cache des assets hashés
- [P0-L2-F02-T3](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F02-squelette-vue-embed.md) (Critique) — Proxy Vite dev vers le binaire Go pour le rechargement à chaud
- [P0-L2-F02-T4](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F02-squelette-vue-embed.md) (Critique) — Vérifier qu'un binaire construit seul sert l'IHM sans Node ni fichier externe
- [P0-L1-F03-T1](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) (Haute) — Maquetter vue d'ensemble, pools, applications, utilisateurs, groupes (libellés humains + terme AWS)
- [P0-L1-F03-T2](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) (Haute) — Maquetter codes locaux, testeur de connexion avec décodage JWT, seed et réglages
- [P0-L1-F03-T3](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) (Haute) — Définir le design system : thèmes clair/sombre/système, sidebar, états vides guidants, confirmations destructives
- [P0-L1-F03-T4](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) (Haute) — Faire valider la maquette par Nicolas et archiver les captures de référence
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
- [P1-L2-F01-T4](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F01-seed-yaml.md) (Critique) — Seed d'exemple ArduinoBlock : super-admin/support/finance, nicolas@exemple.fr avec TOTP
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
- [P1-L5-F03-T4](phase-1-mvp-drop-in/lot-5-mfa-totp/F03-challenge-totp-setup.md) (Critique) — Tests : bon code, mauvais code, session expirée, parcours super-admin ArduinoBlock
- [P1-L6-F01-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F01-api-interne-ihm.md) (Critique) — Endpoints /_ui/api/* : vue d'ensemble, pools, clients, groupes, utilisateurs, codes, testeur
- [P1-L6-F01-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F01-api-interne-ihm.md) (Critique) — Aucun secret réaffiché après création ; jetons seulement via le testeur à la demande
- [P1-L6-F01-T3](phase-1-mvp-drop-in/lot-6-ihm-socle/F01-api-interne-ihm.md) (Critique) — COGNITO_LOCAL_UI=off désactive IHM et API interne ; jeton d'accès optionnel par environnement
- [P1-L6-F01-T4](phase-1-mvp-drop-in/lot-6-ihm-socle/F01-api-interne-ihm.md) (Critique) — Tests d'API interne : lecture, actions simples, désactivation
- [P1-L7-F01-T1](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F01-image-docker-compose.md) (Critique) — Dockerfile multi-étapes : build front, build Go, image scratch non-root, HEALTHCHECK /healthz
- [P1-L7-F01-T2](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F01-image-docker-compose.md) (Critique) — Compose d'exemple : clone + Mailpit + seed en lecture seule + volume optionnel
- [P1-L7-F02-T1](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F02-tests-conformite-mvp.md) (Critique) — Tests d'intégration HTTP des 14 opérations P1, formes de réponses et d'erreurs
- [P1-L7-F02-T3](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F02-tests-conformite-mvp.md) (Critique) — Test client HTTP brut reproduisant les appels ArduinoBlock, vérification JWKS incluse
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
- [P1-L6-F03-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F03-vue-ensemble.md) (Haute) — État du service, endpoint, compteurs pools/utilisateurs/groupes, derniers codes émis
- [P1-L6-F03-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F03-vue-ensemble.md) (Haute) — Variables d'environnement à copier en un clic pour l'application cliente
- [P1-L6-F03-T3](phase-1-mvp-drop-in/lot-6-ihm-socle/F03-vue-ensemble.md) (Haute) — États vides guidants quand aucun pool n'est seedé
- [P1-L6-F04-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F04-consultation-pools-utilisateurs.md) (Haute) — Liste et fiche des groupes d'utilisateurs (politique mot de passe, MFA expliqués)
- [P1-L6-F04-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F04-consultation-pools-utilisateurs.md) (Haute) — Applications : flux autorisés libellés humainement, durées de jetons, secret jamais réaffiché
- [P1-L6-F04-T4](phase-1-mvp-drop-in/lot-6-ihm-socle/F04-consultation-pools-utilisateurs.md) (Haute) — Groupes : membres et précédence
- [P1-L6-F05-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F05-codes-locaux-ihm.md) (Haute) — Liste des codes émis : utilisateur, type, code, expiration, copier en un clic
- [P1-L6-F05-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F05-codes-locaux-ihm.md) (Haute) — Rafraîchissement automatique et distinction confirmation/reset/SMS simulé
- [P1-L6-F06-T1](phase-1-mvp-drop-in/lot-6-ihm-socle/F06-testeur-connexion.md) (Haute) — Choix pool/client, identifiant/mot de passe, réponse réelle affichée
- [P1-L6-F06-T2](phase-1-mvp-drop-in/lot-6-ihm-socle/F06-testeur-connexion.md) (Haute) — Challenge MFA complétable dans le testeur
- [P1-L6-F06-T3](phase-1-mvp-drop-in/lot-6-ihm-socle/F06-testeur-connexion.md) (Haute) — Décodage id/access tokens : claims expliqués, cognito:groups mis en évidence, lien JWKS
- [P1-L6-F06-T4](phase-1-mvp-drop-in/lot-6-ihm-socle/F06-testeur-connexion.md) (Haute) — Erreurs traduites en phrases actionnables, __type AWS visible en détail
- [P1-L7-F04-T1](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F04-doc-demarrage-rapide.md) (Moyenne) — README : compose d'exemple, seed, endpoint, IHM /ui/, codes locaux
- [P1-L7-F04-T2](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F04-doc-demarrage-rapide.md) (Moyenne) — Limites assumées : local uniquement, SigV4 non vérifié, JWT valides jusqu'à expiration
- [P1-L7-F04-T3](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F04-doc-demarrage-rapide.md) (Moyenne) — Exemple d'intégration .env pour une application cliente
