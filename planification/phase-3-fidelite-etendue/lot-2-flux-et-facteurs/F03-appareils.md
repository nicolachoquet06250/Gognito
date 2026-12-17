# P3-L2-F03 — Appareils de confiance

- **Priorité** : Moyenne
- **Rang global d'implémentation** : n°61/83
- **Phase** : 3 — Fidélité étendue · **Lot** : 2 — Flux et facteurs supplémentaires
- **Références** : [SPEC-07](../../../docs/specs/SPEC-07-administration-provisioning.md), [SPEC-11](../../../docs/specs/SPEC-11-couverture-api-phases.md)
- **Statut** : À faire

## Objectif

ConfirmDevice et famille, contournement MFA par appareil connu.

## Tâches

- [ ] P3-L2-F03-T1 (Moyenne) — ConfirmDevice, GetDevice, ListDevices, UpdateDeviceStatus, ForgetDevice
- [ ] P3-L2-F03-T2 (Moyenne) — Challenge d'appareil à la connexion quand le pool l'active
- [ ] P3-L2-F03-T3 (Moyenne) — AdminListDevices, AdminForgetDevice, AdminUpdateDeviceStatus
- [ ] P3-L2-F03-T4 (Moyenne) — Tests appareil confirmé, oublié, MFA contourné puis réexigé

## Critère de fin

Les parcours « appareil de confiance » sont émulés.
