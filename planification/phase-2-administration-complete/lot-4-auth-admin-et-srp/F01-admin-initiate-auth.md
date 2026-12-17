# P2-L4-F01 — AdminInitiateAuth et NEW_PASSWORD_REQUIRED

- **Priorité** : Critique
- **Rang global d'implémentation** : n°40/83
- **Phase** : 2 — Administration complète · **Lot** : 4 — Auth admin et SRP
- **Références** : [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md), [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md)
- **Statut** : À faire

## Objectif

Connexion côté serveur et changement de mot de passe forcé.

## Tâches

- [x] P2-L4-F01-T1 (Critique) — AdminInitiateAuth ADMIN_USER_PASSWORD_AUTH et REFRESH_TOKEN_AUTH, SigV4 accepté non vérifié
- [x] P2-L4-F01-T2 (Critique) — AdminRespondToAuthChallenge : NEW_PASSWORD_REQUIRED, SOFTWARE_TOKEN_MFA
- [x] P2-L4-F01-T3 (Critique) — Mot de passe temporaire expiré : comportement fidèle figé par test
- [x] P2-L4-F01-T4 (Critique) — Tests parcours AdminCreateUser → connexion → nouveau mot de passe → jetons

## Critère de fin

Le parcours utilisateur créé par admin est complet.
