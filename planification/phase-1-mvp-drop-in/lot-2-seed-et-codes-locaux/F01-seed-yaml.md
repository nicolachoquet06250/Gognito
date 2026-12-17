# P1-L2-F01 — Seed déclaratif YAML idempotent

- **Priorité** : Critique
- **Rang global d'implémentation** : n°12/83
- **Phase** : 1 — MVP drop-in · **Lot** : 2 — Seed et codes locaux
- **Références** : [SPEC-08](../../../docs/specs/SPEC-08-seed-configuration-locale.md), [ADR-0006](../../../docs/adr/ADR-0006-seed-declaratif-yaml.md)
- **Statut** : À faire

## Objectif

Démarrer déjà provisionné depuis un fichier versionné avec le projet client.

## Tâches

- [x] P1-L2-F01-T1 (Critique) — Parsing et validation stricte du YAML : pools, clients, groupes, utilisateurs, TOTP pré-enrôlé
- [x] P1-L2-F01-T2 (Critique) — Application idempotente : créer le manquant, préserver l'existant, reset:true explicite
- [x] P1-L2-F01-T3 (Critique) — IDs de pool/client imposables pour un .env client stable
- [x] P1-L2-F01-T4 (Critique) — Seed d'exemple ArduinoBlock : super-admin/support/finance, nicolas@exemple.fr avec TOTP
- [x] P1-L2-F01-T5 (Critique) — Tests : double démarrage sans doublon, seed invalide refusé avec message clair
- [x] P1-L2-F01-T6 (Critique) — Valider le seed contre le schéma d'attributs et la politique du pool avant application

## Critère de fin

docker compose up donne un pool prêt, IDs stables entre démarrages.
