# P1-L6-F01 — API interne /_ui/api et garde-fous

- **Priorité** : Critique
- **Rang global d'implémentation** : n°23/83
- **Phase** : 1 — MVP drop-in · **Lot** : 6 — IHM socle Vue 3
- **Références** : [SPEC-13](../../../docs/specs/SPEC-13-ihm-web.md), [ADR-0013](../../../docs/adr/ADR-0013-ihm-vue3-embarquee-go-embed.md), [ADR-0009](../../../docs/adr/ADR-0009-auth-admin-locale-sans-iam.md)
- **Statut** : À faire

## Objectif

L'IHM consomme les mêmes services du domaine que le protocole AWS.

## Tâches

- [x] P1-L6-F01-T1 (Critique) — Endpoints /_ui/api/* : vue d'ensemble, pools, clients, groupes, utilisateurs, codes, testeur
- [x] P1-L6-F01-T2 (Critique) — Aucun secret réaffiché après création ; jetons seulement via le testeur à la demande
- [x] P1-L6-F01-T3 (Critique) — COGNITO_LOCAL_UI=off désactive IHM et API interne ; jeton d'accès optionnel par environnement
- [x] P1-L6-F01-T4 (Critique) — Tests d'API interne : lecture, actions simples, désactivation

## Critère de fin

Impossible pour l'IHM de diverger du protocole AWS.
