# P3-L1-F03 — Alias de connexion et prévention d'énumération

- **Priorité** : Moyenne
- **Rang global d'implémentation** : n°58/83
- **Phase** : 3 — Fidélité étendue · **Lot** : 1 — Attributs et alias
- **Références** : [SPEC-03](../../../docs/specs/SPEC-03-inscription-confirmation-attributs.md), [SPEC-06](../../../docs/specs/SPEC-06-mots-de-passe-recuperation.md)
- **Statut** : À faire

## Objectif

Se connecter par email/téléphone et ne pas fuiter l'existence des comptes.

## Tâches

- [ ] P3-L1-F03-T1 (Moyenne) — Alias email/téléphone comme identifiants de connexion selon configuration du pool
- [ ] P3-L1-F03-T2 (Moyenne) — PreventUserExistenceErrors : réponses indistinguables sur connexion et mot de passe oublié
- [ ] P3-L1-F03-T3 (Moyenne) — Tests des deux modes, activé et désactivé

## Critère de fin

Les réglages de confidentialité du pool sont fidèlement émulés.
