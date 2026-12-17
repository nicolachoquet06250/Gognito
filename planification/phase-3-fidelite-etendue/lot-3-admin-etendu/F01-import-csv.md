# P3-L3-F01 — Import d'utilisateurs CSV

- **Priorité** : Moyenne
- **Rang global d'implémentation** : n°62/83
- **Phase** : 3 — Fidélité étendue · **Lot** : 3 — Admin étendu
- **Références** : [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md)
- **Statut** : À faire

## Objectif

Jobs d'import comme dans la console, fichiers locaux.

## Tâches

- [ ] P3-L3-F01-T1 (Moyenne) — GetCSVHeader selon le schéma du pool
- [ ] P3-L3-F01-T2 (Moyenne) — Create/Describe/Start/Stop/ListUserImportJobs avec rapport d'erreurs par ligne
- [ ] P3-L3-F01-T3 (Moyenne) — Utilisateurs importés en FORCE_CHANGE_PASSWORD, invitation locale
- [ ] P3-L3-F01-T4 (Moyenne) — Tests import valide, lignes invalides, job arrêté
- [ ] P3-L3-F01-T5 (Moyenne) — Reprise propre après redémarrage pendant un job d'import

## Critère de fin

Migrer un annuaire de test en local par CSV.
