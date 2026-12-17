# P1-L2-F02 — Codes de confirmation et de réinitialisation

- **Priorité** : Critique
- **Rang global d'implémentation** : n°13/83
- **Phase** : 1 — MVP drop-in · **Lot** : 2 — Seed et codes locaux
- **Références** : [SPEC-03](../../../docs/specs/SPEC-03-inscription-confirmation-attributs.md), [SPEC-06](../../../docs/specs/SPEC-06-mots-de-passe-recuperation.md), [ADR-0007](../../../docs/adr/ADR-0007-codes-locaux-mailpit-logs.md)
- **Statut** : À faire

## Objectif

De vrais codes : aléatoires, expirants, limités en tentatives, hachés au repos.

## Tâches

- [ ] P1-L2-F02-T1 (Critique) — Génération 6 chiffres, stockage haché, expiration configurable par type de code
- [ ] P1-L2-F02-T2 (Critique) — Limite de tentatives et invalidation du code précédent au renvoi
- [ ] P1-L2-F02-T3 (Critique) — Vérification : CodeMismatchException, ExpiredCodeException, code consommé au succès
- [ ] P1-L2-F02-T4 (Critique) — Tests avec horloge injectable : expiration, tentatives, renvoi

## Critère de fin

Codes indiscernables de ceux du vrai Cognito, sauf leur livraison locale.
