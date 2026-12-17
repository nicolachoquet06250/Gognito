# P1-L5-F01 — AssociateSoftwareToken et VerifySoftwareToken

- **Priorité** : Critique
- **Rang global d'implémentation** : n°21/83
- **Phase** : 1 — MVP drop-in · **Lot** : 5 — MFA TOTP
- **Références** : [SPEC-05](../../../docs/specs/SPEC-05-mfa-totp.md), [ADR-0012](../../../docs/adr/ADR-0012-secrets-hachage-chiffrement.md)
- **Statut** : À faire

## Objectif

Enrôlement TOTP réel, compatible applications d'authentification.

## Tâches

- [x] P1-L5-F01-T1 (Critique) — Secret base32 RFC 6238 (SHA-1, 30 s, 6 chiffres, fenêtre ±1), inactif avant vérification
- [x] P1-L5-F01-T2 (Critique) — VerifySoftwareToken : Status SUCCESS, code faux → erreur fidèle
- [x] P1-L5-F01-T3 (Critique) — Secret TOTP chiffré AES-256-GCM au repos, jamais journalisé ni réaffiché
- [x] P1-L5-F01-T4 (Critique) — Tests avec générateur TOTP déterministe et horloge injectable

## Critère de fin

Enrôlement avec une vraie application d'authentification réussi.
