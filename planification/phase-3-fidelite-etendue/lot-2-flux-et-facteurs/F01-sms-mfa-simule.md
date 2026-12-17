# P3-L2-F01 — SMS MFA simulé et choix du facteur

- **Priorité** : Moyenne
- **Rang global d'implémentation** : n°59/83
- **Phase** : 3 — Fidélité étendue · **Lot** : 2 — Flux et facteurs supplémentaires
- **Références** : [SPEC-05](../../../docs/specs/SPEC-05-mfa-totp.md)
- **Statut** : À faire

## Objectif

Second facteur SMS sans envoi réel, code livré localement.

## Tâches

- [ ] P3-L2-F01-T1 (Moyenne) — Challenge SMS_MFA à la connexion, code dans logs/Mailpit/IHM
- [ ] P3-L2-F01-T2 (Moyenne) — Choix du facteur quand TOTP et SMS coexistent (SELECT_MFA_TYPE)
- [ ] P3-L2-F01-T3 (Moyenne) — SetUserMFAPreference étendu au SMS, GetUser cohérent
- [ ] P3-L2-F01-T4 (Moyenne) — Tests connexion SMS, mauvais code, préférence de facteur

## Critère de fin

Les applications avec SMS MFA se testent en local.
