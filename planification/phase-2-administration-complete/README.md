# Phase 2 — Administration complète

Admin* complet, SRP, NEW_PASSWORD_REQUIRED et IHM complète : provisionner et administrer tout localement, par script comme par IHM.

**6 lots · 19 fonctionnalités · 67 tâches**

## Lot 1 — [Pools et clients CRUD](lot-1-pools-et-clients-crud/README.md)

- [P2-L1-F01 — CRUD des user pools](lot-1-pools-et-clients-crud/F01-crud-user-pools.md) · Critique · n°36/83 · 4 tâches
- [P2-L1-F02 — CRUD des clients d'application](lot-1-pools-et-clients-crud/F02-crud-clients.md) · Critique · n°37/83 · 4 tâches
- [P2-L1-F03 — Configuration MFA et politique du pool](lot-1-pools-et-clients-crud/F03-config-mfa-politique-pool.md) · Haute · n°42/83 · 4 tâches

## Lot 2 — [Groupes](lot-2-groupes/README.md)

- [P2-L2-F01 — CRUD des groupes](lot-2-groupes/F01-crud-groupes.md) · Haute · n°43/83 · 3 tâches
- [P2-L2-F02 — Membres des groupes et claim cognito:groups](lot-2-groupes/F02-membres-groupes.md) · Critique · n°38/83 · 3 tâches

## Lot 3 — [Utilisateurs admin](lot-3-utilisateurs-admin/README.md)

- [P2-L3-F01 — AdminCreateUser et invitation locale](lot-3-utilisateurs-admin/F01-admin-create-user.md) · Critique · n°39/83 · 4 tâches
- [P2-L3-F02 — AdminGet/Update/Delete/Disable/Enable/Confirm](lot-3-utilisateurs-admin/F02-admin-gestion-utilisateur.md) · Haute · n°44/83 · 4 tâches
- [P2-L3-F03 — AdminSetUserPassword et AdminResetUserPassword](lot-3-utilisateurs-admin/F03-admin-mots-de-passe.md) · Haute · n°45/83 · 3 tâches
- [P2-L3-F04 — ListUsers avec filtres et pagination](lot-3-utilisateurs-admin/F04-list-users.md) · Haute · n°46/83 · 4 tâches

## Lot 4 — [Auth admin et SRP](lot-4-auth-admin-et-srp/README.md)

- [P2-L4-F01 — AdminInitiateAuth et NEW_PASSWORD_REQUIRED](lot-4-auth-admin-et-srp/F01-admin-initiate-auth.md) · Critique · n°40/83 · 4 tâches
- [P2-L4-F02 — USER_SRP_AUTH et challenge PASSWORD_VERIFIER](lot-4-auth-admin-et-srp/F02-user-srp-auth.md) · Haute · n°47/83 · 5 tâches
- [P2-L4-F03 — AdminUserGlobalSignOut et AdminSetUserMFAPreference](lot-4-auth-admin-et-srp/F03-admin-signout-mfa.md) · Moyenne · n°51/83 · 3 tâches

## Lot 5 — [IHM complète](lot-5-ihm-complete/README.md)

- [P2-L5-F01 — IHM : CRUD pools et applications](lot-5-ihm-complete/F01-ihm-crud-pools-clients.md) · Haute · n°48/83 · 4 tâches
- [P2-L5-F02 — IHM : CRUD utilisateurs et groupes](lot-5-ihm-complete/F02-ihm-crud-utilisateurs-groupes.md) · Haute · n°49/83 · 5 tâches
- [P2-L5-F03 — IHM : seed exportable et réglages locaux](lot-5-ihm-complete/F03-ihm-seed-reglages.md) · Moyenne · n°52/83 · 3 tâches
- [P2-L5-F04 — IHM : aide contextuelle et anglais](lot-5-ihm-complete/F04-ihm-aide-i18n.md) · Moyenne · n°53/83 · 3 tâches

## Lot 6 — [Conformité phase 2](lot-6-conformite-phase-2/README.md)

- [P2-L6-F01 — Script AWS CLI de provisioning de bout en bout](lot-6-conformite-phase-2/F01-script-aws-cli.md) · Critique · n°41/83 · 3 tâches
- [P2-L6-F02 — Compatibilité Amplify sur SRP](lot-6-conformite-phase-2/F02-compat-amplify-srp.md) · Haute · n°50/83 · 2 tâches
- [P2-L6-F03 — Matrice SPEC-11 et documentation phase 2](lot-6-conformite-phase-2/F03-matrice-doc-phase-2.md) · Moyenne · n°54/83 · 2 tâches
