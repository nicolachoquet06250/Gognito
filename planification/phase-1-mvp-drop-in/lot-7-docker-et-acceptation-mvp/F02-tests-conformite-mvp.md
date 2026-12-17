# P1-L7-F02 — Tests de conformité du MVP

- **Priorité** : Critique
- **Rang global d'implémentation** : n°25/83
- **Phase** : 1 — MVP drop-in · **Lot** : 7 — Docker et acceptation MVP
- **Références** : [SPEC-12](../../../docs/specs/SPEC-12-tests-conformite.md), [SPEC-01](../../../docs/specs/SPEC-01-protocole-compatibilite-api.md), [SPEC-11](../../../docs/specs/SPEC-11-couverture-api-phases.md)
- **Statut** : À faire

## Objectif

Prouver le drop-in : protocole, SDK et client brut.

## Tâches

- [x] P1-L7-F02-T1 (Critique) — Tests d'intégration HTTP des 14 opérations P1, formes de réponses et d'erreurs
- [x] P1-L7-F02-T2 (Critique) — Test SDK AWS Go v2 contre le clone (endpoint seul changé)
- [x] P1-L7-F02-T3 (Critique) — Test client HTTP brut reproduisant les appels d'un client Cognito typique, vérification JWKS incluse
- [x] P1-L7-F02-T4 (Critique) — Matrice SPEC-11 : chaque opération P1 couverte par au moins un test

## Critère de fin

La couverture P1 est prouvée par tests, pas affirmée.
