# P6-L2-F01 — Workflow de release et image GHCR

- **Priorité** : Haute
- **Rang global d'implémentation** : n°86/87
- **Phase** : 6 — Release 1.0 · **Lot** : 2 — Publication
- **Références** : [guide Docker](../../../docs/guide-docker.md)
- **Statut** : Terminé

## Objectif

Publication en un tag, une fois le workflow copié par Nicolas.

## Tâches

- [x] P6-L2-F01-T1 (Haute) — ci/release.yml prêt à copier : tag v* → tests, artefacts, release GitHub, image GHCR multi-arch
- [x] P6-L2-F01-T2 (Haute) — Copie de ci/release.yml dans .github/workflows/ par Nicolas (permission workflows absente du connecteur)
- [x] P6-L2-F01-T3 (Haute) — Tag v1.0.0 et publication de la release par Nicolas

## Critère de fin

Release GitHub v1.0.0 publiée avec artefacts et image GHCR.

## Preuve de fermeture (2026-12-17)

Workflow copié dans `.github/workflows/` par Nicolas, tag `v1.0.0`
posé sur `main` et release publiée avec son autorisation :
https://github.com/nicolachoquet06250/Gognito/releases/tag/v1.0.0
(5 archives, checksums, SBOM) et image GHCR multi-arch publique.
