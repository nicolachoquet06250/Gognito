# Phase 6 — Release 1.0 et packaging

Choisi par Nicolas le 2026-12-17 après le merge de la phase 5 :
packager la 1.0.0 (binaires multi-plateformes reproductibles,
checksums, SBOM, workflow de release prêt à copier, durcissement et
documentation d'installation). La publication elle-même (copie du
workflow, tag `v1.0.0`, release GitHub, image GHCR) reste la décision
et le geste de Nicolas.

**3 lots · 4 fonctionnalités · 13 tâches** (nouvelles : totaux portés
à 87 fonctionnalités et 324 tâches). Les 9 tâches restantes des
phases 0-5 (Docker/CI, acceptation ArduinoBlock, libellés) restent
ouvertes, inchangées.

- [Packaging](lot-1-packaging/README.md)
- [Publication](lot-2-publication/README.md)
- [Durcissement et documentation](lot-3-durcissement-docs/README.md)

Version cible : **1.0.0**. Critère de fin : artefacts construits et
vérifiés en réel localement, tout prêt pour que Nicolas publie en
copiant `ci/release.yml` et en taggant `v1.0.0`.
