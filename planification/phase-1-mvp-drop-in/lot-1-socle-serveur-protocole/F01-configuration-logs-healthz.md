# P1-L1-F01 — Configuration, logs structurés, healthz

- **Priorité** : Critique
- **Rang global d'implémentation** : n°8/83
- **Phase** : 1 — MVP drop-in · **Lot** : 1 — Socle serveur et protocole
- **Références** : [SPEC-08](../../../docs/specs/SPEC-08-seed-configuration-locale.md), [SPEC-09](../../../docs/specs/SPEC-09-docker-exploitation-locale.md), [SPEC-10](../../../docs/specs/SPEC-10-securite-limites-non-objectifs.md)
- **Statut** : À faire

## Objectif

Configurer le service par l'environnement avec des défauts sûrs pour le local.

## Tâches

- [ ] P1-L1-F01-T1 (Critique) — Variables COGNITO_LOCAL_* : port 9229, adresse d'écoute, base, seed, livraison des codes, niveau de log, IHM on/off
- [ ] P1-L1-F01-T2 (Critique) — Logs structurés stdout sans secret ni jeton complet, avertissement local uniquement au démarrage
- [ ] P1-L1-F01-T3 (Critique) — GET /healthz pour compose/CI et arrêt propre sur SIGTERM
- [ ] P1-L1-F01-T4 (Critique) — Tests de configuration : défauts, surcharges, valeurs invalides refusées clairement

## Critère de fin

Démarrage configurable, healthz vert, aucun secret dans les logs.
