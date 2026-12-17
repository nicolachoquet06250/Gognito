# Kanban — clone de Cognito en Go

**Global : 25/311 tâches terminées · 0 en cours · 4/83 fonctionnalités terminées**

Généré par `scripts/kanban.py` depuis les fichiers de fonctionnalités — ne pas éditer à la main.

## Phase 0 — Cadrage et fondations

25/28 tâches terminées · 0 en cours · 4/7 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
  doing[En cours]
    P0-L2-F02[P0-L2-F02 · Critique · Squelette Vue 3 embarqué via go:embed · 4 tâches]
    P0-L1-F03[P0-L1-F03 · Haute · Maquette de l'IHM Vue 3 · 5 tâches]
    P0-L2-F03[P0-L2-F03 · Haute · CI build, tests et image Docker · 4 tâches]
  done[Terminé]
    P0-L1-F01[P0-L1-F01 · Critique · Validation des décisions ouvertes · 4 tâches]
    P0-L1-F02[P0-L1-F02 · Critique · Dépôt Git et conventions de travail · 4 tâches]
    P0-L2-F01[P0-L2-F01 · Critique · Squelette Go du binaire unique · 4 tâches]
    P0-L2-F04[P0-L2-F04 · Moyenne · Scripts de développement · 3 tâches]
```

## Phase 1 — MVP drop-in

0/123 tâches terminées · 0 en cours · 0/28 fonctionnalités terminées

```mermaid
kanban
  todo[À faire]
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
    P1-L7-F03[P1-L7-F03 · Critique · Acceptation ArduinoBlock Studio sans mode dev · 4 tâches]
    P1-L2-F03[P1-L2-F03 · Haute · Livraison locale : logs, Mailpit, /_dev/codes · 5 tâches]
    P1-L3-F03[P1-L3-F03 · Haute · GetUser et DeleteUser · 4 tâches]
    P1-L5-F02[P1-L5-F02 · Haute · SetUserMFAPreference et état MFA dans GetUser · 4 tâches]
    P1-L6-F02[P1-L6-F02 · Haute · Shell IHM et design system · 5 tâches]
    P1-L6-F03[P1-L6-F03 · Haute · Vue d'ensemble et configuration à copier · 3 tâches]
    P1-L6-F04[P1-L6-F04 · Haute · Consultation pools, applications, groupes, utilisateurs · 4 tâches]
    P1-L6-F05[P1-L6-F05 · Haute · Codes et messages locaux dans l'IHM · 3 tâches]
    P1-L6-F06[P1-L6-F06 · Haute · Testeur de connexion et décodage JWT · 4 tâches]
    P1-L7-F04[P1-L7-F04 · Moyenne · Documentation de démarrage rapide et limites · 3 tâches]
  doing[En cours]
  done[Terminé]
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
- [P0-L2-F04-T1](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F04-scripts-dev.md) (Moyenne) — Makefile ou scripts/ : dev (Go + Vite), test, build, docker, kanban
- [P0-L2-F04-T2](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F04-scripts-dev.md) (Moyenne) — Script de démarrage compose local avec seed d'exemple et Mailpit
- [P0-L2-F04-T3](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F04-scripts-dev.md) (Moyenne) — Documentation des commandes dans le README racine
