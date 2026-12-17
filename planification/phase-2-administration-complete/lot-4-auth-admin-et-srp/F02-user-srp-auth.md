# P2-L4-F02 — USER_SRP_AUTH et challenge PASSWORD_VERIFIER

- **Priorité** : Haute
- **Rang global d'implémentation** : n°47/83
- **Phase** : 2 — Administration complète · **Lot** : 4 — Auth admin et SRP
- **Références** : [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md), [SPEC-11](../../../docs/specs/SPEC-11-couverture-api-phases.md)
- **Statut** : À faire

## Objectif

Compatibilité Amplify et SDK qui ne font que du SRP.

## Tâches

- [ ] P2-L4-F02-T1 (Haute) — InitiateAuth USER_SRP_AUTH : paramètres SRP du pool, challenge PASSWORD_VERIFIER
- [ ] P2-L4-F02-T2 (Haute) — Vérification de la preuve SRP, enchaînement MFA si requis
- [ ] P2-L4-F02-T3 (Haute) — SecretHash et flux client ALLOW_USER_SRP_AUTH respectés
- [ ] P2-L4-F02-T4 (Haute) — Test avec un client SRP réel (Amplify ou équivalent)
- [ ] P2-L4-F02-T5 (Haute) — Paramètres SRP propres à chaque pool, isolation vérifiée entre pools

## Critère de fin

Un client Amplify se connecte au clone sans mode mot de passe.
