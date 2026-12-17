# P1-L4-F01 — InitiateAuth USER_PASSWORD_AUTH

- **Priorité** : Critique
- **Rang global d'implémentation** : n°17/83
- **Phase** : 1 — MVP drop-in · **Lot** : 4 — Authentification et jetons
- **Références** : [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md)
- **Statut** : À faire

## Objectif

Connexion par mot de passe avec états de compte et flux autorisés par client.

## Tâches

- [ ] P1-L4-F01-T1 (Critique) — Vérification identifiants, compte confirmé/activé, SecretHash, flux autorisé sur le client
- [ ] P1-L4-F01-T2 (Critique) — Erreurs fidèles : NotAuthorized, UserNotFound, UserNotConfirmed
- [ ] P1-L4-F01-T3 (Critique) — Limitation locale des échecs répétés, désactivable pour les tests
- [ ] P1-L4-F01-T4 (Critique) — Aiguillage vers challenge MFA ou émission directe des jetons
- [ ] P1-L4-F01-T5 (Critique) — Tests nominaux, mauvais mot de passe, non confirmé, flux interdit

## Critère de fin

Connexion ArduinoBlock sans MFA fonctionnelle contre le clone.
