# P2-L4-F03 — AdminUserGlobalSignOut et AdminSetUserMFAPreference

- **Priorité** : Moyenne
- **Rang global d'implémentation** : n°51/83
- **Phase** : 2 — Administration complète · **Lot** : 4 — Auth admin et SRP
- **Références** : [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md), [SPEC-05](../../../docs/specs/SPEC-05-mfa-totp.md)
- **Statut** : À faire

## Objectif

Déconnexion forcée et MFA pilotés par l'admin.

## Tâches

- [ ] P2-L4-F03-T1 (Moyenne) — AdminUserGlobalSignOut révoque tous les refresh de l'utilisateur
- [ ] P2-L4-F03-T2 (Moyenne) — AdminSetUserMFAPreference active/désactive le TOTP d'un utilisateur
- [ ] P2-L4-F03-T3 (Moyenne) — Effets vérifiés à la connexion suivante et dans GetUser

## Critère de fin

L'admin local peut déconnecter et réinitialiser le MFA d'un compte.
