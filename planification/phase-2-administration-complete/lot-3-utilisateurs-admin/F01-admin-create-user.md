# P2-L3-F01 — AdminCreateUser et invitation locale

- **Priorité** : Critique
- **Rang global d'implémentation** : n°39/83
- **Phase** : 2 — Administration complète · **Lot** : 3 — Utilisateurs admin
- **Références** : [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md), [SPEC-06](../../../docs/specs/SPEC-06-mots-de-passe-recuperation.md)
- **Statut** : À faire

## Objectif

Créer des utilisateurs par l'admin, mot de passe temporaire ou permanent.

## Tâches

- [x] P2-L3-F01-T1 (Critique) — AdminCreateUser : attributs, mot de passe temporaire (FORCE_CHANGE_PASSWORD) ou permanent
- [x] P2-L3-F01-T2 (Critique) — Message d'invitation livré localement (logs/Mailpit/IHM), aucun envoi réel
- [x] P2-L3-F01-T3 (Critique) — Doublon et politique de mot de passe : erreurs fidèles
- [x] P2-L3-F01-T4 (Critique) — Tests création temporaire puis première connexion

## Critère de fin

Provisionnement d'utilisateurs par script, comme en production.
