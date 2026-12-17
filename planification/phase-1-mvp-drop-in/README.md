# Phase 1 — MVP drop-in

Les 14 opérations du MVP + JWKS + seed YAML + Docker + socle IHM : reproduire le cœur de Cognito User Pools en local, pour n'importe quelle application cliente.

**7 lots · 27 fonctionnalités · 119 tâches** (+ 1 fonctionnalité retirée)

## Lot 1 — [Socle serveur et protocole](lot-1-socle-serveur-protocole/README.md)

- [P1-L1-F01 — Configuration, logs structurés, healthz](lot-1-socle-serveur-protocole/F01-configuration-logs-healthz.md) · Critique · n°8/83 · 4 tâches
- [P1-L1-F02 — Routeur AWS JSON 1.1 et erreurs AWS](lot-1-socle-serveur-protocole/F02-routeur-aws-json.md) · Critique · n°9/83 · 6 tâches
- [P1-L1-F03 — Stockage SQLite et migrations](lot-1-socle-serveur-protocole/F03-stockage-sqlite.md) · Critique · n°10/83 · 4 tâches
- [P1-L1-F04 — Modèle de domaine pools/clients/utilisateurs/groupes](lot-1-socle-serveur-protocole/F04-modele-domaine.md) · Critique · n°11/83 · 4 tâches

## Lot 2 — [Seed et codes locaux](lot-2-seed-et-codes-locaux/README.md)

- [P1-L2-F01 — Seed déclaratif YAML idempotent](lot-2-seed-et-codes-locaux/F01-seed-yaml.md) · Critique · n°12/83 · 6 tâches
- [P1-L2-F02 — Codes de confirmation et de réinitialisation](lot-2-seed-et-codes-locaux/F02-codes-confirmation-reset.md) · Critique · n°13/83 · 4 tâches
- [P1-L2-F03 — Livraison locale : logs, Mailpit, /_dev/codes](lot-2-seed-et-codes-locaux/F03-livraison-locale-codes.md) · Haute · n°27/83 · 5 tâches

## Lot 3 — [Inscription et compte](lot-3-inscription-et-compte/README.md)

- [P1-L3-F01 — SignUp, politique de mot de passe, SecretHash](lot-3-inscription-et-compte/F01-signup-secret-hash.md) · Critique · n°14/83 · 6 tâches
- [P1-L3-F02 — ConfirmSignUp et ResendConfirmationCode](lot-3-inscription-et-compte/F02-confirm-resend.md) · Critique · n°15/83 · 4 tâches
- [P1-L3-F03 — GetUser et DeleteUser](lot-3-inscription-et-compte/F03-getuser-deleteuser.md) · Haute · n°28/83 · 4 tâches
- [P1-L3-F04 — ForgotPassword, ConfirmForgotPassword, ChangePassword](lot-3-inscription-et-compte/F04-forgot-change-password.md) · Critique · n°16/83 · 5 tâches

## Lot 4 — [Authentification et jetons](lot-4-authentification-et-jetons/README.md)

- [P1-L4-F01 — InitiateAuth USER_PASSWORD_AUTH](lot-4-authentification-et-jetons/F01-initiate-auth-password.md) · Critique · n°17/83 · 5 tâches
- [P1-L4-F02 — JWT RS256, claims Cognito et JWKS](lot-4-authentification-et-jetons/F02-jwt-jwks.md) · Critique · n°18/83 · 6 tâches
- [P1-L4-F03 — Refresh tokens, REFRESH_TOKEN_AUTH, révocation](lot-4-authentification-et-jetons/F03-refresh-revocation.md) · Critique · n°19/83 · 5 tâches
- [P1-L4-F04 — Sessions de challenge opaques](lot-4-authentification-et-jetons/F04-sessions-challenge.md) · Critique · n°20/83 · 4 tâches

## Lot 5 — [MFA TOTP](lot-5-mfa-totp/README.md)

- [P1-L5-F01 — AssociateSoftwareToken et VerifySoftwareToken](lot-5-mfa-totp/F01-associate-verify-totp.md) · Critique · n°21/83 · 4 tâches
- [P1-L5-F02 — SetUserMFAPreference et état MFA dans GetUser](lot-5-mfa-totp/F02-preferences-mfa.md) · Haute · n°29/83 · 4 tâches
- [P1-L5-F03 — Challenges SOFTWARE_TOKEN_MFA et MFA_SETUP](lot-5-mfa-totp/F03-challenge-totp-setup.md) · Critique · n°22/83 · 4 tâches

## Lot 6 — [IHM socle Vue 3](lot-6-ihm-socle/README.md)

- [P1-L6-F01 — API interne /_ui/api et garde-fous](lot-6-ihm-socle/F01-api-interne-ihm.md) · Critique · n°23/83 · 4 tâches
- [P1-L6-F02 — Shell IHM et design system](lot-6-ihm-socle/F02-shell-design-system.md) · Haute · n°30/83 · 5 tâches
- [P1-L6-F03 — Vue d'ensemble et configuration à copier](lot-6-ihm-socle/F03-vue-ensemble.md) · Haute · n°31/83 · 3 tâches
- [P1-L6-F04 — Consultation pools, applications, groupes, utilisateurs](lot-6-ihm-socle/F04-consultation-pools-utilisateurs.md) · Haute · n°32/83 · 4 tâches
- [P1-L6-F05 — Codes et messages locaux dans l'IHM](lot-6-ihm-socle/F05-codes-locaux-ihm.md) · Haute · n°33/83 · 3 tâches
- [P1-L6-F06 — Testeur de connexion et décodage JWT](lot-6-ihm-socle/F06-testeur-connexion.md) · Haute · n°34/83 · 4 tâches

## Lot 7 — [Docker et conformité MVP](lot-7-docker-et-acceptation-mvp/README.md)

- [P1-L7-F01 — Image Docker scratch et compose d'exemple](lot-7-docker-et-acceptation-mvp/F01-image-docker-compose.md) · Critique · n°24/83 · 5 tâches
- [P1-L7-F02 — Tests de conformité du MVP](lot-7-docker-et-acceptation-mvp/F02-tests-conformite-mvp.md) · Critique · n°25/83 · 4 tâches
- [P1-L7-F03 — Acceptation applicative (retirée le 2026-12-17, projet autonome)](lot-7-docker-et-acceptation-mvp/F03-acceptation-arduinoblock.md) · ne compte plus au kanban
- [P1-L7-F04 — Documentation de démarrage rapide et limites](lot-7-docker-et-acceptation-mvp/F04-doc-demarrage-rapide.md) · Moyenne · n°35/83 · 3 tâches
