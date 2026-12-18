# P8-L1-F01 — Enrôlement TOTP dans le testeur de connexion

- **Priorité** : Haute
- **Rang global d'implémentation** : n°92/92
- **Phase** : 8 — Améliorations console · **Lot** : 1 — Testeur de connexion
- **Références** : [guide d'administration](../../../docs/guide-administration.md), SPEC-13 (IHM)
- **Statut** : Terminé

## Objectif

Demandé par Nicolas le 2026-12-18 : activer le 2FA TOTP entièrement
depuis la console. Avant, le réglage MFA de l'annuaire existait mais
l'enrôlement (`MFA_SETUP`) n'était possible que via une application
cliente ; le testeur ne gérait que le code TOTP d'un compte déjà
enrôlé.

## Tâches

- [x] P8-L1-F01-T1 (Haute) — Endpoints testeur d'enrôlement (`/_ui/api/testeur/enrolement` + `/valider`, session MFA_SETUP ou access token volontaire) et outils MCP/WebMCP correspondants
- [x] P8-L1-F01-T2 (Haute) — Écran d'enrôlement du testeur : QR code otpauth (uqr, SVG local), secret copiable, code à 6 chiffres, erreur sans perte du secret/session, libellés FR/EN ; bouton d'activation volontaire après connexion si MFA optionnel
- [x] P8-L1-F01-T3 (Haute) — Tests Go (flux MFA_SETUP complet + volontaire OPTIONAL) et Vitest (parcours mocké, code faux puis jetons)
- [x] P8-L1-F01-T4 (Haute) — Guide d'administration pas à pas « Activer la double authentification », CHANGELOG

## Critère de fin

Annuaire MFA obligatoire + utilisateur non enrôlé : connexion dans le
testeur → QR scannable → code → jetons ; reconnexion demandant le
code TOTP. Prouvé par tests et parcours réel sur binaire seedé.
