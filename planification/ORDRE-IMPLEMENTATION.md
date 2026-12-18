# Ordre d'implémentation — clone de Cognito en Go

Ordre implicite : **phase, puis priorité, puis lot, puis numéro de fonctionnalité**.
Généré par `scripts/kanban.py` — ne pas éditer à la main.

| Rang | Fonctionnalité | Priorité | Phase / Lot | Tâches | Statut |
|---|---|---|---|---|---|
| 1 | [P0-L1-F01 — Validation des décisions ouvertes](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F01-validation-decisions-ouvertes.md) | Critique | P0 / L1 | 4/4 | Terminé |
| 2 | [P0-L1-F02 — Dépôt Git et conventions de travail](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F02-depot-conventions.md) | Critique | P0 / L1 | 4/4 | Terminé |
| 3 | [P0-L2-F01 — Squelette Go du binaire unique](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F01-squelette-go.md) | Critique | P0 / L2 | 4/4 | Terminé |
| 4 | [P0-L2-F02 — Squelette Vue 3 embarqué via go:embed](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F02-squelette-vue-embed.md) | Critique | P0 / L2 | 4/4 | Terminé |
| 5 | [P0-L1-F03 — Maquette de l'IHM Vue 3](phase-0-cadrage-et-fondations/lot-1-decisions-et-depot/F03-maquette-ihm.md) | Haute | P0 / L1 | 5/5 | Terminé |
| 6 | [P0-L2-F03 — CI build, tests et image Docker](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F03-ci-build-tests.md) | Haute | P0 / L2 | 4/4 | Terminé |
| 7 | [P0-L2-F04 — Scripts de développement](phase-0-cadrage-et-fondations/lot-2-toolchain-et-qualite/F04-scripts-dev.md) | Moyenne | P0 / L2 | 3/3 | Terminé |
| 8 | [P1-L1-F01 — Configuration, logs structurés, healthz](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F01-configuration-logs-healthz.md) | Critique | P1 / L1 | 4/4 | Terminé |
| 9 | [P1-L1-F02 — Routeur AWS JSON 1.1 et erreurs AWS](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F02-routeur-aws-json.md) | Critique | P1 / L1 | 6/6 | Terminé |
| 10 | [P1-L1-F03 — Stockage SQLite et migrations](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F03-stockage-sqlite.md) | Critique | P1 / L1 | 4/4 | Terminé |
| 11 | [P1-L1-F04 — Modèle de domaine pools/clients/utilisateurs/groupes](phase-1-mvp-drop-in/lot-1-socle-serveur-protocole/F04-modele-domaine.md) | Critique | P1 / L1 | 4/4 | Terminé |
| 12 | [P1-L2-F01 — Seed déclaratif YAML idempotent](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F01-seed-yaml.md) | Critique | P1 / L2 | 6/6 | Terminé |
| 13 | [P1-L2-F02 — Codes de confirmation et de réinitialisation](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F02-codes-confirmation-reset.md) | Critique | P1 / L2 | 4/4 | Terminé |
| 14 | [P1-L3-F01 — SignUp, politique de mot de passe, SecretHash](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F01-signup-secret-hash.md) | Critique | P1 / L3 | 6/6 | Terminé |
| 15 | [P1-L3-F02 — ConfirmSignUp et ResendConfirmationCode](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F02-confirm-resend.md) | Critique | P1 / L3 | 4/4 | Terminé |
| 16 | [P1-L3-F04 — ForgotPassword, ConfirmForgotPassword, ChangePassword](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F04-forgot-change-password.md) | Critique | P1 / L3 | 5/5 | Terminé |
| 17 | [P1-L4-F01 — InitiateAuth USER_PASSWORD_AUTH](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F01-initiate-auth-password.md) | Critique | P1 / L4 | 5/5 | Terminé |
| 18 | [P1-L4-F02 — JWT RS256, claims Cognito et JWKS](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F02-jwt-jwks.md) | Critique | P1 / L4 | 6/6 | Terminé |
| 19 | [P1-L4-F03 — Refresh tokens, REFRESH_TOKEN_AUTH, révocation](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F03-refresh-revocation.md) | Critique | P1 / L4 | 5/5 | Terminé |
| 20 | [P1-L4-F04 — Sessions de challenge opaques](phase-1-mvp-drop-in/lot-4-authentification-et-jetons/F04-sessions-challenge.md) | Critique | P1 / L4 | 4/4 | Terminé |
| 21 | [P1-L5-F01 — AssociateSoftwareToken et VerifySoftwareToken](phase-1-mvp-drop-in/lot-5-mfa-totp/F01-associate-verify-totp.md) | Critique | P1 / L5 | 4/4 | Terminé |
| 22 | [P1-L5-F03 — Challenges SOFTWARE_TOKEN_MFA et MFA_SETUP](phase-1-mvp-drop-in/lot-5-mfa-totp/F03-challenge-totp-setup.md) | Critique | P1 / L5 | 4/4 | Terminé |
| 23 | [P1-L6-F01 — API interne /_ui/api et garde-fous](phase-1-mvp-drop-in/lot-6-ihm-socle/F01-api-interne-ihm.md) | Critique | P1 / L6 | 4/4 | Terminé |
| 24 | [P1-L7-F01 — Image Docker scratch et compose d'exemple](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F01-image-docker-compose.md) | Critique | P1 / L7 | 5/5 | Terminé |
| 25 | [P1-L7-F02 — Tests de conformité du MVP](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F02-tests-conformite-mvp.md) | Critique | P1 / L7 | 4/4 | Terminé |
| 26 | [P1-L2-F03 — Livraison locale : logs, Mailpit, /_dev/codes](phase-1-mvp-drop-in/lot-2-seed-et-codes-locaux/F03-livraison-locale-codes.md) | Haute | P1 / L2 | 5/5 | Terminé |
| 27 | [P1-L3-F03 — GetUser et DeleteUser](phase-1-mvp-drop-in/lot-3-inscription-et-compte/F03-getuser-deleteuser.md) | Haute | P1 / L3 | 4/4 | Terminé |
| 28 | [P1-L5-F02 — SetUserMFAPreference et état MFA dans GetUser](phase-1-mvp-drop-in/lot-5-mfa-totp/F02-preferences-mfa.md) | Haute | P1 / L5 | 4/4 | Terminé |
| 29 | [P1-L6-F02 — Shell IHM et design system](phase-1-mvp-drop-in/lot-6-ihm-socle/F02-shell-design-system.md) | Haute | P1 / L6 | 5/5 | Terminé |
| 30 | [P1-L6-F03 — Vue d'ensemble et configuration à copier](phase-1-mvp-drop-in/lot-6-ihm-socle/F03-vue-ensemble.md) | Haute | P1 / L6 | 3/3 | Terminé |
| 31 | [P1-L6-F04 — Consultation pools, applications, groupes, utilisateurs](phase-1-mvp-drop-in/lot-6-ihm-socle/F04-consultation-pools-utilisateurs.md) | Haute | P1 / L6 | 4/4 | Terminé |
| 32 | [P1-L6-F05 — Codes et messages locaux dans l'IHM](phase-1-mvp-drop-in/lot-6-ihm-socle/F05-codes-locaux-ihm.md) | Haute | P1 / L6 | 3/3 | Terminé |
| 33 | [P1-L6-F06 — Testeur de connexion et décodage JWT](phase-1-mvp-drop-in/lot-6-ihm-socle/F06-testeur-connexion.md) | Haute | P1 / L6 | 4/4 | Terminé |
| 34 | [P1-L7-F04 — Documentation de démarrage rapide et limites](phase-1-mvp-drop-in/lot-7-docker-et-acceptation-mvp/F04-doc-demarrage-rapide.md) | Moyenne | P1 / L7 | 3/3 | Terminé |
| 35 | [P2-L1-F01 — CRUD des user pools](phase-2-administration-complete/lot-1-pools-et-clients-crud/F01-crud-user-pools.md) | Critique | P2 / L1 | 4/4 | Terminé |
| 36 | [P2-L1-F02 — CRUD des clients d'application](phase-2-administration-complete/lot-1-pools-et-clients-crud/F02-crud-clients.md) | Critique | P2 / L1 | 4/4 | Terminé |
| 37 | [P2-L2-F02 — Membres des groupes et claim cognito:groups](phase-2-administration-complete/lot-2-groupes/F02-membres-groupes.md) | Critique | P2 / L2 | 3/3 | Terminé |
| 38 | [P2-L3-F01 — AdminCreateUser et invitation locale](phase-2-administration-complete/lot-3-utilisateurs-admin/F01-admin-create-user.md) | Critique | P2 / L3 | 4/4 | Terminé |
| 39 | [P2-L4-F01 — AdminInitiateAuth et NEW_PASSWORD_REQUIRED](phase-2-administration-complete/lot-4-auth-admin-et-srp/F01-admin-initiate-auth.md) | Critique | P2 / L4 | 4/4 | Terminé |
| 40 | [P2-L6-F01 — Script AWS CLI de provisioning de bout en bout](phase-2-administration-complete/lot-6-conformite-phase-2/F01-script-aws-cli.md) | Critique | P2 / L6 | 3/3 | Terminé |
| 41 | [P2-L1-F03 — Configuration MFA et politique du pool](phase-2-administration-complete/lot-1-pools-et-clients-crud/F03-config-mfa-politique-pool.md) | Haute | P2 / L1 | 4/4 | Terminé |
| 42 | [P2-L2-F01 — CRUD des groupes](phase-2-administration-complete/lot-2-groupes/F01-crud-groupes.md) | Haute | P2 / L2 | 3/3 | Terminé |
| 43 | [P2-L3-F02 — AdminGet/Update/Delete/Disable/Enable/Confirm](phase-2-administration-complete/lot-3-utilisateurs-admin/F02-admin-gestion-utilisateur.md) | Haute | P2 / L3 | 4/4 | Terminé |
| 44 | [P2-L3-F03 — AdminSetUserPassword et AdminResetUserPassword](phase-2-administration-complete/lot-3-utilisateurs-admin/F03-admin-mots-de-passe.md) | Haute | P2 / L3 | 3/3 | Terminé |
| 45 | [P2-L3-F04 — ListUsers avec filtres et pagination](phase-2-administration-complete/lot-3-utilisateurs-admin/F04-list-users.md) | Haute | P2 / L3 | 4/4 | Terminé |
| 46 | [P2-L4-F02 — USER_SRP_AUTH et challenge PASSWORD_VERIFIER](phase-2-administration-complete/lot-4-auth-admin-et-srp/F02-user-srp-auth.md) | Haute | P2 / L4 | 5/5 | Terminé |
| 47 | [P2-L5-F01 — IHM : CRUD pools et applications](phase-2-administration-complete/lot-5-ihm-complete/F01-ihm-crud-pools-clients.md) | Haute | P2 / L5 | 4/4 | Terminé |
| 48 | [P2-L5-F02 — IHM : CRUD utilisateurs et groupes](phase-2-administration-complete/lot-5-ihm-complete/F02-ihm-crud-utilisateurs-groupes.md) | Haute | P2 / L5 | 5/5 | Terminé |
| 49 | [P2-L6-F02 — Compatibilité Amplify sur SRP](phase-2-administration-complete/lot-6-conformite-phase-2/F02-compat-amplify-srp.md) | Haute | P2 / L6 | 2/2 | Terminé |
| 50 | [P2-L4-F03 — AdminUserGlobalSignOut et AdminSetUserMFAPreference](phase-2-administration-complete/lot-4-auth-admin-et-srp/F03-admin-signout-mfa.md) | Moyenne | P2 / L4 | 3/3 | Terminé |
| 51 | [P2-L5-F03 — IHM : seed exportable et réglages locaux](phase-2-administration-complete/lot-5-ihm-complete/F03-ihm-seed-reglages.md) | Moyenne | P2 / L5 | 3/3 | Terminé |
| 52 | [P2-L5-F04 — IHM : aide contextuelle et anglais](phase-2-administration-complete/lot-5-ihm-complete/F04-ihm-aide-i18n.md) | Moyenne | P2 / L5 | 3/3 | Terminé |
| 53 | [P2-L6-F03 — Matrice SPEC-11 et documentation phase 2](phase-2-administration-complete/lot-6-conformite-phase-2/F03-matrice-doc-phase-2.md) | Moyenne | P2 / L6 | 2/2 | Terminé |
| 54 | [P3-L1-F01 — UpdateUserAttributes et vérification d'attribut](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F01-update-verify-attributs.md) | Haute | P3 / L1 | 4/4 | Terminé |
| 55 | [P3-L4-F01 — Limites de débit et erreurs restantes](phase-3-fidelite-etendue/lot-4-robustesse/F01-limites-debit-erreurs.md) | Haute | P3 / L4 | 3/3 | Terminé |
| 56 | [P3-L1-F02 — AddCustomAttributes et attributs custom:*](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F02-attributs-personnalises.md) | Moyenne | P3 / L1 | 3/3 | Terminé |
| 57 | [P3-L1-F03 — Alias de connexion et prévention d'énumération](phase-3-fidelite-etendue/lot-1-attributs-et-alias/F03-alias-enumeration.md) | Moyenne | P3 / L1 | 3/3 | Terminé |
| 58 | [P3-L2-F01 — SMS MFA simulé et choix du facteur](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F01-sms-mfa-simule.md) | Moyenne | P3 / L2 | 4/4 | Terminé |
| 59 | [P3-L2-F02 — GetTokensFromRefreshToken et rotation du refresh](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F02-refresh-rotation.md) | Moyenne | P3 / L2 | 3/3 | Terminé |
| 60 | [P3-L2-F03 — Appareils de confiance](phase-3-fidelite-etendue/lot-2-flux-et-facteurs/F03-appareils.md) | Moyenne | P3 / L2 | 4/4 | Terminé |
| 61 | [P3-L3-F01 — Import d'utilisateurs CSV](phase-3-fidelite-etendue/lot-3-admin-etendu/F01-import-csv.md) | Moyenne | P3 / L3 | 5/5 | Terminé |
| 62 | [P3-L3-F03 — Domaines, resource servers, identity providers simulés](phase-3-fidelite-etendue/lot-3-admin-etendu/F03-domaines-resource-servers.md) | Moyenne | P3 / L3 | 4/4 | Terminé |
| 63 | [P3-L4-F02 — Pagination, filtres et messages d'erreur exhaustifs](phase-3-fidelite-etendue/lot-4-robustesse/F02-pagination-filtres-messages.md) | Moyenne | P3 / L4 | 3/3 | Terminé |
| 64 | [P3-L4-F03 — Charge locale et fuzz du protocole](phase-3-fidelite-etendue/lot-4-robustesse/F03-charge-fuzz.md) | Moyenne | P3 / L4 | 3/3 | Terminé |
| 65 | [P3-L4-F04 — IHM : écrans de la fidélité étendue](phase-3-fidelite-etendue/lot-4-robustesse/F04-ihm-phase-3.md) | Moyenne | P3 / L4 | 3/3 | Terminé |
| 66 | [P3-L3-F02 — Tags de ressources](phase-3-fidelite-etendue/lot-3-admin-etendu/F02-tags.md) | Basse | P3 / L3 | 3/3 | Terminé |
| 67 | [P3-L3-F04 — AdminDeleteUserAttributes et appareils admin](phase-3-fidelite-etendue/lot-3-admin-etendu/F04-admin-attributs-appareils.md) | Basse | P3 / L3 | 3/3 | Terminé |
| 68 | [P4-L1-F01 — Pages de connexion hébergées](phase-4-extensions/lot-1-hosted-ui-oidc/F01-pages-hebergees.md) | Moyenne | P4 / L1 | 3/3 | Terminé |
| 69 | [P4-L1-F02 — OAuth2 authorization code, PKCE, userinfo, logout](phase-4-extensions/lot-1-hosted-ui-oidc/F02-oauth2-oidc.md) | Moyenne | P4 / L1 | 4/4 | Terminé |
| 70 | [P4-L2-F01 — Fournisseur d'identité OIDC simulé](phase-4-extensions/lot-2-federation-simulee/F01-idp-oidc-simule.md) | Moyenne | P4 / L2 | 3/3 | Terminé |
| 71 | [P4-L3-F01 — Webhooks pre-signup, post-confirmation, pre/post-auth](phase-4-extensions/lot-3-triggers-webhooks/F01-webhooks-cycle-vie.md) | Moyenne | P4 / L3 | 3/3 | Terminé |
| 72 | [P4-L4-F01 — GetId et GetOpenIdToken](phase-4-extensions/lot-4-identity-pools-simules/F01-getid-openid.md) | Moyenne | P4 / L4 | 3/3 | Terminé |
| 73 | [P4-L5-F01 — Connexion par code email/SMS (USER_AUTH)](phase-4-extensions/lot-5-passwordless-webauthn/F01-otp-email-sms.md) | Moyenne | P4 / L5 | 3/3 | Terminé |
| 74 | [P4-L5-F02 — WebAuthn et passkeys](phase-4-extensions/lot-5-passwordless-webauthn/F02-webauthn-passkeys.md) | Moyenne | P4 / L5 | 3/3 | Terminé |
| 75 | [P4-L1-F03 — Clients OAuth, scopes et consentement](phase-4-extensions/lot-1-hosted-ui-oidc/F03-clients-oauth-scopes.md) | Basse | P4 / L1 | 3/3 | Terminé |
| 76 | [P4-L2-F02 — Liaison de comptes fédérés](phase-4-extensions/lot-2-federation-simulee/F02-liaison-comptes.md) | Basse | P4 / L2 | 3/3 | Terminé |
| 77 | [P4-L2-F03 — SAML simulé](phase-4-extensions/lot-2-federation-simulee/F03-saml-simule.md) | Basse | P4 / L2 | 3/3 | Terminé |
| 78 | [P4-L3-F02 — Challenge personnalisé via webhook](phase-4-extensions/lot-3-triggers-webhooks/F02-custom-challenge.md) | Basse | P4 / L3 | 3/3 | Terminé |
| 79 | [P4-L3-F03 — Custom message et migration d'utilisateur](phase-4-extensions/lot-3-triggers-webhooks/F03-custom-message-migration.md) | Basse | P4 / L3 | 3/3 | Terminé |
| 80 | [P4-L4-F02 — GetCredentialsForIdentity simulé](phase-4-extensions/lot-4-identity-pools-simules/F02-credentials-temporaires.md) | Basse | P4 / L4 | 3/3 | Terminé |
| 81 | [P4-L4-F03 — Rôles simulés par groupe et claim](phase-4-extensions/lot-4-identity-pools-simules/F03-roles-simules.md) | Basse | P4 / L4 | 2/2 | Terminé |
| 82 | [P4-L5-F03 — Choix et préférences de facteurs modernes](phase-4-extensions/lot-5-passwordless-webauthn/F03-facteurs-choix.md) | Basse | P4 / L5 | 3/3 | Terminé |
| 83 | [P6-L1-F01 — Binaires multi-plateformes reproductibles](phase-6-release-1-0/lot-1-packaging/F01-binaires-multiplateformes.md) | Haute | P6 / L1 | 4/4 | Terminé |
| 84 | [P6-L1-F02 — CHANGELOG et notes de release](phase-6-release-1-0/lot-1-packaging/F02-changelog-notes.md) | Haute | P6 / L1 | 2/2 | Terminé |
| 85 | [P6-L2-F01 — Workflow de release et image GHCR](phase-6-release-1-0/lot-2-publication/F01-workflow-release.md) | Haute | P6 / L2 | 3/3 | Terminé |
| 86 | [P6-L3-F01 — Durcissement release et docs d'installation](phase-6-release-1-0/lot-3-durcissement-docs/F01-durcissement-docs.md) | Moyenne | P6 / L3 | 4/4 | Terminé |
| 87 | [P7-L1-F01 — Catalogue d'outils unique et serveur MCP HTTP](phase-7-mcp-et-webmcp/lot-1-serveur-mcp/F01-catalogue-et-mcp-http.md) | Critique | P7 / L1 | 3/3 | Terminé |
| 88 | [P7-L1-F02 — Transport stdio et sécurité locale](phase-7-mcp-et-webmcp/lot-1-serveur-mcp/F02-stdio-et-securite.md) | Critique | P7 / L1 | 3/3 | Terminé |
| 89 | [P7-L2-F01 — Enregistrement WebMCP dans l'IHM Vue 3](phase-7-mcp-et-webmcp/lot-2-outils-webmcp/F01-enregistrement-webmcp.md) | Critique | P7 / L2 | 3/3 | Terminé |
| 90 | [P7-L3-F02 — Preuves réelles et version 1.1.0](phase-7-mcp-et-webmcp/lot-3-docs-et-preuves/F02-preuves.md) | Critique | P7 / L3 | 3/3 | Terminé |
| 91 | [P7-L3-F01 — Spec, ADR, guide et README](phase-7-mcp-et-webmcp/lot-3-docs-et-preuves/F01-docs.md) | Haute | P7 / L3 | 2/2 | Terminé |
| 92 | [P8-L1-F01 — Enrôlement TOTP dans le testeur de connexion](phase-8-ameliorations-console/lot-1-testeur/F01-enrolement-totp-testeur.md) | Haute | P8 / L1 | 4/4 | Terminé |
