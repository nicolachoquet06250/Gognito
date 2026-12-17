# SPEC-11 — Matrice de couverture API par phase

- **Statut** : à jour phase 3 (0.4.0) — opérations P3 implémentées et testées (voir ci-dessous)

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
| InitiateAuth (`USER_SRP_AUTH` ✅ 0.3.0, `CUSTOM_AUTH`) | P2 / P4 | SPEC-04 |
| RespondToAuthChallenge (`SOFTWARE_TOKEN_MFA`, `MFA_SETUP`) | P1 | SPEC-05 |
| RespondToAuthChallenge (`NEW_PASSWORD_REQUIRED`, `PASSWORD_VERIFIER`) ✅ 0.3.0 | P2 | SPEC-04 |
| RespondToAuthChallenge (`SMS_MFA`, `SELECT_MFA_TYPE`, `DEVICE_SRP_AUTH`) ✅ 0.4.0 | P3 | SPEC-05 |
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
| WebAuthn : Start/CompleteWebAuthnRegistration, List/DeleteWebAuthnCredential | P4 | — |
| SetUserSettings, GetUserAuthFactors, UpdateAuthEventFeedback | — | SPEC-10 |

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
| AdminLinkProviderForUser / AdminDisableProviderForUser | P4 | — |
| Risk configuration, log delivery, réplicas, branding, termes | — | SPEC-10 |

## 3. Hors API User Pools

| Surface | Phase |
|---|---|
| JWKS `/{userPoolId}/.well-known/jwks.json` | P1 |
| Healthcheck `/healthz`, endpoints `/_dev/*` optionnels | P1 |
| IHM web Vue 3 `/ui/` + API interne `/_ui/api/*` (SPEC-13) | P1 socle, P2 complète |
| Hosted UI / OAuth2 / OIDC local | P4 |
| Lambda triggers → webhooks locaux | P4 |
| Identity Pools (`GetId`, `GetCredentialsForIdentity`…) | P4 |
