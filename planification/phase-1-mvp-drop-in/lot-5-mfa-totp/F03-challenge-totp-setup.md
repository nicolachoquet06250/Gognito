# P1-L5-F03 — Challenges SOFTWARE_TOKEN_MFA et MFA_SETUP

- **Priorité** : Critique
- **Rang global d'implémentation** : n°22/83
- **Phase** : 1 — MVP drop-in · **Lot** : 5 — MFA TOTP
- **Références** : [SPEC-05](../../../docs/specs/SPEC-05-mfa-totp.md), [SPEC-04](../../../docs/specs/SPEC-04-authentification-jetons-sessions.md)
- **Statut** : À faire

## Objectif

La connexion avec second facteur, et l'enrôlement forcé quand le pool l'exige.

## Tâches

- [x] P1-L5-F03-T1 (Critique) — Connexion TOTP actif → challenge SOFTWARE_TOKEN_MFA + Session
- [x] P1-L5-F03-T2 (Critique) — RespondToAuthChallenge SOFTWARE_TOKEN_MFA_CODE : jetons si code valide, erreur fidèle sinon
- [x] P1-L5-F03-T3 (Critique) — Pool MFA ON sans facteur enrôlé → challenge MFA_SETUP avec AssociateSoftwareToken par Session
- [x] P1-L5-F03-T4 (Critique) — Tests : bon code, mauvais code, session expirée, parcours super-admin ArduinoBlock

## Critère de fin

Le TOTP obligatoire de l'admin ArduinoBlock fonctionne en local.
