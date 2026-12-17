# P1-L1-F04 — Modèle de domaine pools/clients/utilisateurs/groupes

- **Priorité** : Critique
- **Rang global d'implémentation** : n°11/83
- **Phase** : 1 — MVP drop-in · **Lot** : 1 — Socle serveur et protocole
- **Références** : [SPEC-02](../../../docs/specs/SPEC-02-user-pools-clients-groupes.md), [ADR-0011](../../../docs/adr/ADR-0011-architecture-modulaire-operations.md)
- **Statut** : À faire

## Objectif

Le cœur métier isolé du HTTP et de la base, testable seul.

## Tâches

- [ ] P1-L1-F04-T1 (Critique) — Entités pool (politique mot de passe, MFA, schéma d'attributs), client (secret, flux, durées), utilisateur (statut, attributs), groupe (précédence)
- [ ] P1-L1-F04-T2 (Critique) — Isolation stricte entre pools : mêmes emails indépendants d'un pool à l'autre
- [ ] P1-L1-F04-T3 (Critique) — Identifiants au format Cognito : pool <région>_<suffixe>, clientId, sub UUID
- [ ] P1-L1-F04-T4 (Critique) — Tests unitaires du domaine sans HTTP ni base

## Critère de fin

Modèle testé seul, isolation des pools prouvée.
