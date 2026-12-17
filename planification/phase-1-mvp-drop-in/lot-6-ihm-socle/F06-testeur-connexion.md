# P1-L6-F06 — Testeur de connexion et décodage JWT

- **Priorité** : Haute
- **Rang global d'implémentation** : n°34/83
- **Phase** : 1 — MVP drop-in · **Lot** : 6 — IHM socle Vue 3
- **Références** : [SPEC-13](../../../docs/specs/SPEC-13-ihm-web.md), [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md)
- **Statut** : À faire

## Objectif

Simuler un login et lire les jetons, claims expliqués.

## Tâches

- [x] P1-L6-F06-T1 (Haute) — Choix pool/client, identifiant/mot de passe, réponse réelle affichée
- [x] P1-L6-F06-T2 (Haute) — Challenge MFA complétable dans le testeur
- [x] P1-L6-F06-T3 (Haute) — Décodage id/access tokens : claims expliqués, cognito:groups mis en évidence, lien JWKS
- [x] P1-L6-F06-T4 (Haute) — Erreurs traduites en phrases actionnables, __type AWS visible en détail

## Critère de fin

Tester une connexion TOTP et lire ses claims sans outil externe.
