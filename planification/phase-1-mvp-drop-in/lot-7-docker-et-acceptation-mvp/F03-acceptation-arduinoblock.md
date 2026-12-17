# P1-L7-F03 — Acceptation ArduinoBlock Studio sans mode dev

- **Priorité** : Critique
- **Rang global d'implémentation** : n°26/83
- **Phase** : 1 — MVP drop-in · **Lot** : 7 — Docker et acceptation MVP
- **Références** : [SPEC-00](../../../docs/specs/SPEC-00-vue-ensemble-perimetre.md), [SPEC-12](../../../docs/specs/SPEC-12-tests-conformite.md), [ADR-0004](../../../docs/adr/ADR-0004-jetons-jwt-rs256-jwks.md)
- **Statut** : À faire

## Objectif

Le critère de sortie de la phase 1, sur l'application réelle de Nicolas.

## Tâches

- [ ] P1-L7-F03-T1 (Critique) — Rendre l'émetteur/JWKS configurable par environnement côté ArduinoBlock (petit changement app)
- [ ] P1-L7-F03-T2 (Critique) — Parcours complet : inscription, code local, confirmation, connexion, enrôlement TOTP, challenge, dashboard, admin super-admin
- [ ] P1-L7-F03-T3 (Critique) — Refresh de session et déconnexion globale vérifiés dans l'application
- [ ] P1-L7-F03-T4 (Critique) — Mode dev factice désactivé pendant tout le parcours, écarts consignés dans les specs

## Critère de fin

ArduinoBlock SaaS fonctionne en local contre le clone, sans triche.
