# P1-L2-F03 — Livraison locale : logs, Mailpit, /_dev/codes

- **Priorité** : Haute
- **Rang global d'implémentation** : n°27/83
- **Phase** : 1 — MVP drop-in · **Lot** : 2 — Seed et codes locaux
- **Références** : [SPEC-08](../../../docs/specs/SPEC-08-seed-configuration-locale.md), [ADR-0007](../../../docs/adr/ADR-0007-codes-locaux-mailpit-logs.md), [SPEC-10](../../../docs/specs/SPEC-10-securite-limites-non-objectifs.md)
- **Statut** : À faire

## Objectif

Récupérer les codes à la main, par email local, ou par les tests automatisés.

## Tâches

- [x] P1-L2-F03-T1 (Haute) — Codes toujours dans les logs structurés (utilisateur, type, expiration)
- [x] P1-L2-F03-T2 (Haute) — Envoi SMTP optionnel vers Mailpit avec email de confirmation/reset lisible
- [x] P1-L2-F03-T3 (Haute) — GET /_dev/codes désactivé par défaut, avertissement au démarrage quand actif
- [x] P1-L2-F03-T4 (Haute) — POST /_dev/reset optionnel : vider puis réappliquer le seed
- [x] P1-L2-F03-T5 (Haute) — Tests des trois canaux et de leur désactivation

## Critère de fin

Un code se récupère en < 10 secondes, sans fouiller ni réseau externe.
