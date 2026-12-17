# SPEC-11 — Matrice de couverture API par phase

- **Statut** : à jour phase 5 (0.6.0) — conformité externe prouvée (jose, openid-client, SDK AWS Go v2, Amplify SRP+MFA : [tests/conformance](../../tests/conformance/README.md)) ; écart corrigé : identifiants générés alphanumériques comme AWS (un `_` dans le suffixe de pool cassait SRP/Amplify)

Légende : **P1** MVP drop-in · **P2** administration complète ·
**P3** fidélité étendue · **P4** extensions · **—** non-objectif
(SPEC-10). Toute opération absente répond une erreur explicite
(EX-00-2), et cette matrice est la source de vérité de la couverture :
elle est mise à jour dans le même changement que le code.

## 1. Authentification et compte (client)

| Opération | Phase | Spec |
|---|---|---|
| SignUp | P1 | SPEC-03 |
| ConfirmSignUp | P1 | SPEC-03 |
| ResendConfirmationCode | P1 | SPEC-03 |
| InitiateAuth (`USER_PASSWORD_AUTH`, `REFRESH_TOKEN_AUTH`) | P1 | SPEC-04 |
| InitiateAuth (`USER_SRP_AUTH` ✅ 0.3.0, `CUSTOM_AUTH` ✅ 0.5.0, `USER_AUTH` OTP/WebAuthn ✅ 0.5.0) | P2 / P4 | SPEC-04 |
| RespondToAuthChallenge (`SOFTWARE_TOKEN_MFA`, `MFA_SETUP`) | P1 | SPEC-05 |
| RespondToAuthChallenge (`NEW_PASSWORD_REQUIRED`, `PASSWORD_VERIFIER`) ✅ 0.3.0 | P2 | SPEC-04 |
| RespondToAuthChallenge (`SMS_MFA`, `SELECT_MFA_TYPE`, `DEVICE_SRP_AUTH`) ✅ 0.4.0 | P3 | SPEC-05 |
| RespondToAuthChallenge (`SELECT_CHALLENGE`, `EMAIL_OTP`, `SMS_OTP`, `WEB_AUTHN`, `CUSTOM_CHALLENGE`) ✅ 0.5.0 | P4 | SPEC-04 |
| ForgotPassword / ConfirmForgotPassword | P1 | SPEC-06 |
| ChangePassword | P1 | SPEC-06 |
| GetUser | P1 | SPEC-03 |
| DeleteUser | P1 | SPEC-03 |
| GlobalSignOut / RevokeToken | P1 | SPEC-04 |
| AssociateSoftwareToken / VerifySoftwareToken | P1 | SPEC-05 |
| SetUserMFAPreference | P1 | SPEC-05 |
| UpdateUserAttributes / DeleteUserAttributes ✅ 0.4.0 | P3 | SPEC-03 |
| GetUserAttributeVerificationCode / VerifyUserAttribute ✅ 0.4.0 | P3 | SPEC-03 |
| GetTokensFromRefreshToken (+ rotation refresh) ✅ 0.4.0 | P3 | SPEC-04 |
| Appareils : ConfirmDevice, ForgetDevice, GetDevice, ListDevices, UpdateDeviceStatus ✅ 0.4.0 | P3 | SPEC-07 |
| WebAuthn : Start/CompleteWebAuthnRegistration, List/DeleteWebAuthnCredential ✅ 0.5.0 (attestation none/packed réelle) | P4 | guide-extensions |
| GetUserAuthFactors ✅ 0.5.0 (+ extension locale SetUserAuthFactorPreference) | P4 | guide-extensions |
| SetUserSettings, UpdateAuthEventFeedback | — | SPEC-10 |

## 2. Administration (signé SigV4, non vérifié par défaut)

| Opération | Phase | Spec |
|---|---|---|
| CreateUserPool / DescribeUserPool / UpdateUserPool / DeleteUserPool / ListUserPools | P2 ✅ 0.3.0 | SPEC-02 |
| CreateUserPoolClient / Describe / Update / Delete / ListUserPoolClients | P2 ✅ 0.3.0 | SPEC-02 |
| GetUserPoolMfaConfig / SetUserPoolMfaConfig | P2 ✅ 0.3.0 | SPEC-02 |
| CreateGroup / GetGroup / UpdateGroup / DeleteGroup / ListGroups / ListUsersInGroup | P2 ✅ 0.3.0 | SPEC-02 |
| AdminAddUserToGroup / AdminRemoveUserFromGroup / AdminListGroupsForUser | P2 ✅ 0.3.0 | SPEC-02 |
| AdminCreateUser / AdminGetUser / AdminUpdateUserAttributes / AdminDeleteUser | P2 ✅ 0.3.0 | SPEC-07 |
| AdminConfirmSignUp / AdminDisableUser / AdminEnableUser | P2 ✅ 0.3.0 | SPEC-07 |
| AdminSetUserPassword / AdminResetUserPassword | P2 ✅ 0.3.0 | SPEC-06 |
| AdminInitiateAuth / AdminRespondToAuthChallenge | P2 ✅ 0.3.0 | SPEC-07 |
| AdminUserGlobalSignOut / AdminSetUserMFAPreference | P2 ✅ 0.3.0 | SPEC-07 |
| ListUsers (filtres, pagination) | P2 ✅ 0.3.0 | SPEC-07 |
| AddCustomAttributes ✅ 0.4.0 | P3 | SPEC-02 |
| AdminDeleteUserAttributes, appareils admin ✅ 0.4.0 | P3 | SPEC-07 |
| Import CSV : GetCSVHeader, Create/Describe/Start/Stop/ListUserImportJobs ✅ 0.4.0 (S3 simulé local) | P3 | SPEC-07 |
| Tags : TagResource / UntagResource / ListTagsForResource ✅ 0.4.0 | P3 | SPEC-07 |
| Domaines, resource servers, identity providers (CRUD simulé) ✅ 0.4.0 | P3 | SPEC-07 |
| AdminLinkProviderForUser / AdminDisableProviderForUser ✅ 0.5.0 | P4 | guide-extensions |
| Risk configuration, log delivery, réplicas, branding, termes | — | SPEC-10 |

## 3. Hors API User Pools

| Surface | Phase |
|---|---|
| JWKS `/{userPoolId}/.well-known/jwks.json` | P1 |
| Healthcheck `/healthz`, endpoints `/_dev/*` optionnels | P1 |
| IHM web Vue 3 `/ui/` + API interne `/_ui/api/*` (SPEC-13) | P1 socle, P2 complète |
| Hosted UI / OAuth2 / OIDC local ✅ 0.5.0, pages hébergées Vue 3 ✅ 0.6.0 (PKCE, implicit, client_credentials) | P4/P5 |
| Lambda triggers → webhooks locaux ✅ 0.5.0 (pre/post, custom message, migration, custom challenge) | P4 |
| Identity Pools (`GetId`, `GetOpenIdToken`, `GetCredentialsForIdentity` factices…) ✅ 0.5.0 | P4 |
| IdP OIDC simulé intégré + SAML simulé non signé ✅ 0.5.0 | P4 |
