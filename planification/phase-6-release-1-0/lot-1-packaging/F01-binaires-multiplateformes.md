# P6-L1-F01 — Binaires multi-plateformes reproductibles

- **Priorité** : Haute
- **Rang global d'implémentation** : n°84/87
- **Phase** : 6 — Release 1.0 · **Lot** : 1 — Packaging
- **Références** : [SPEC-09](../../../docs/specs/SPEC-09-docker-exploitation-locale.md)
- **Statut** : Terminé

## Objectif

`scripts/release.sh` produit les archives de release vérifiables.

## Tâches

- [x] P6-L1-F01-T1 (Haute) — scripts/release.sh : 5 plateformes, CGO désactivé, IHM embarquée, -trimpath, version injectée
- [x] P6-L1-F01-T2 (Haute) — Archives reproductibles tar.gz/zip avec README, LICENSE, CHANGELOG, seed d'exemple
- [x] P6-L1-F01-T3 (Haute) — Checksums SHA256 et SBOM CycloneDX des modules Go, tailles mesurées
- [x] P6-L1-F01-T4 (Haute) — Exécution réelle : artefacts vérifiés (file, checksums, binaire linux /healthz 1.0.0 + /ui/), dist/ nettoyé

## Critère de fin

Les 5 archives sont construites et vérifiées localement.
