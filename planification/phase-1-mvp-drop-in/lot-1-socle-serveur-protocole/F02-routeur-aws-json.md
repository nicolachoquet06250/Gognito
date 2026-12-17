# P1-L1-F02 — Routeur AWS JSON 1.1 et erreurs AWS

- **Priorité** : Critique
- **Rang global d'implémentation** : n°9/83
- **Phase** : 1 — MVP drop-in · **Lot** : 1 — Socle serveur et protocole
- **Références** : [SPEC-01](../../../docs/specs/SPEC-01-protocole-compatibilite-api.md), [ADR-0002](../../../docs/adr/ADR-0002-compatibilite-filaire-aws-json.md)
- **Statut** : À faire

## Objectif

Parler exactement le protocole Cognito : dispatch X-Amz-Target, formes et erreurs identiques.

## Tâches

- [ ] P1-L1-F02-T1 (Critique) — POST / : dispatch par X-Amz-Target AWSCognitoIdentityProviderService.<Opération>
- [ ] P1-L1-F02-T2 (Critique) — Erreurs {__type, message} avec les noms d'exceptions AWS et bons codes HTTP
- [ ] P1-L1-F02-T3 (Critique) — Opération inconnue ou non implémentée : erreur explicite nommant l'opération
- [ ] P1-L1-F02-T4 (Critique) — CORS Access-Control-Allow-Origin configurable, * par défaut comme le vrai service
- [ ] P1-L1-F02-T5 (Critique) — Tests filaires : en-têtes, corps, erreurs, opération inconnue
- [ ] P1-L1-F02-T6 (Critique) — Journaliser opération, durée et statut sans jamais journaliser le corps

## Critère de fin

Un client HTTP brut et le SDK Go parlent au clone sans adaptation.
