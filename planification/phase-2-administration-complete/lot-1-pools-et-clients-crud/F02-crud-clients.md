# P2-L1-F02 — CRUD des clients d'application

- **Priorité** : Critique
- **Rang global d'implémentation** : n°37/83
- **Phase** : 2 — Administration complète · **Lot** : 1 — Pools et clients CRUD
- **Références** : [SPEC-02](../../../docs/specs/SPEC-02-user-pools-clients-groupes.md), [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md)
- **Statut** : À faire

## Objectif

Applications avec secret, flux explicites et durées de jetons configurables.

## Tâches

- [x] P2-L1-F02-T1 (Critique) — CreateUserPoolClient : secret optionnel affiché une fois, ExplicitAuthFlows, durées id/access/refresh
- [x] P2-L1-F02-T2 (Critique) — Describe/Update/Delete/ListUserPoolClients
- [x] P2-L1-F02-T3 (Critique) — Flux non autorisé refusé à la connexion comme le vrai service
- [x] P2-L1-F02-T4 (Critique) — Tests : client avec et sans secret, SecretHash, flux interdits

## Critère de fin

Clients provisionnables par API, comportement de connexion conforme.
