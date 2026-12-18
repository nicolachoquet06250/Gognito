# Planification — clone de Cognito en Go

> Nom de travail **Gognito** (à valider). Clone de Cognito en Go, local
> uniquement, dockerisable, IHM Vue 3 intégrée au binaire.
> Specs : [`../docs/specs/`](../docs/specs/README.md) ·
> ADR : [`../docs/adr/`](../docs/adr/README.md)

## Synthèse

**9 phases (0 à 8) · 31 lots · 92 fonctionnalités · 338 tâches** (1 fonctionnalité d'acceptation applicative retirée le 2026-12-17 : projet autonome, sans lien avec une application particulière)

| Phase | Lots | Fonctionnalités | Tâches | Objectif |
|---|---|---|---|---|
| [0 — Cadrage et fondations](phase-0-cadrage-et-fondations/README.md) | 2 | 7 | 28 | Valider les décisions ouvertes et poser le dépôt, la maquette IHM et la toolchain avant tout code produit. |
| [1 — MVP drop-in](phase-1-mvp-drop-in/README.md) | 7 | 27 | 119 | Les 14 opérations du MVP + JWKS + seed YAML + Docker + socle IHM : reproduire le cœur de Cognito User Pools en local. |
| [2 — Administration complète](phase-2-administration-complete/README.md) | 6 | 19 | 67 | Admin* complet, SRP, NEW_PASSWORD_REQUIRED et IHM complète : provisionner et administrer tout localement, par script comme par IHM. |
| [3 — Fidélité étendue](phase-3-fidelite-etendue/README.md) | 4 | 14 | 48 | Attributs, appareils, import, tags et robustesse : plus de trou sur le User Pools cœur. |
| [4 — Extensions](phase-4-extensions/README.md) | 5 | 15 | 45 | À décider après la phase 2 : Hosted UI/OIDC, fédération simulée, triggers webhooks, Identity Pools, passwordless et WebAuthn. |
| [5 — Consolidation](phase-5-consolidation/README.md) | 4 | — | — | Fermer les 22 tâches restantes des phases 0-4 (regroupement, aucune tâche nouvelle). |
| [6 — Release 1.0 et packaging](phase-6-release-1-0/README.md) | 3 | 4 | 13 | Binaires multi-plateformes reproductibles, checksums/SBOM, workflow de release prêt à copier, durcissement et docs d'installation ; publication par Nicolas. |
| [7 — MCP et WebMCP](phase-7-mcp-et-webmcp/README.md) | 3 | 5 | 14 | Serveur MCP intégré (HTTP + stdio) et outils WebMCP dans l'IHM, catalogue unique exhaustif à parité prouvée ; version 1.1.0. |
| [8 — Améliorations console](phase-8-ameliorations-console/README.md) | 1 | 1 | 4 | Améliorations d'usage demandées après la 1.2.1 : enrôlement TOTP dans le testeur de connexion. |

Priorités des fonctionnalités : Critique 29 · Haute 22 · Moyenne 23 · Basse 10.
Priorités des tâches : Critique 126 · Haute 86 · Moyenne 74 · Basse 29.

Le **MVP** est la phase 1 (après le cadrage de la phase 0) : les
14 opérations du MVP, JWKS, seed YAML,
Docker et socle IHM — critère de sortie : le parcours Cognito cœur
(inscription, confirmation, connexion, TOTP, JWKS) passe en local,
prouvé par les tests de conformité.
La phase 5 (consolidation, 2026-12-17) regroupe les tâches restantes
sans en créer de nouvelles.

## Organisation

- Un répertoire par phase, un sous-répertoire par lot, un fichier par
  fonctionnalité (`F<nn>-<slug>.md`).
- IDs stables : fonctionnalité `P<phase>-L<lot>-F<nn>`, tâche
  `P<phase>-L<lot>-F<nn>-T<n>`.
- Chaque fonctionnalité porte sa priorité (Critique > Haute > Moyenne >
  Basse, relative à sa phase), son rang global d'implémentation, ses
  références specs/ADR, ses tâches en cases à cocher et son critère de fin.

## Ordre d'implémentation implicite

**Phase, puis priorité, puis lot, puis numéro de fonctionnalité.**
La liste complète ordonnée est générée dans
[`ORDRE-IMPLEMENTATION.md`](ORDRE-IMPLEMENTATION.md) ; le suivi visuel
est dans [`KANBAN.md`](KANBAN.md).

## Règles de suivi

- Cases à cocher : `- [ ]` à faire, `- [~]` en cours, `- [x]` terminée.
- Démarrer, terminer ou rouvrir une tâche se fait par le script, qui
  régénère kanban et ordre d'implémentation :

  ```bash
  python3 scripts/kanban.py demarrer P1-L1-F01-T1
  python3 scripts/kanban.py terminer P1-L1-F01-T1
  python3 scripts/kanban.py rouvrir  P1-L1-F01-T1
  python3 scripts/kanban.py            # régénère seulement
  ```

- Une tâche n'est « terminée » que tests verts à l'appui ; une
  fonctionnalité n'est terminée que toutes ses tâches cochées et son
  critère de fin vérifié.
- Specs, ADR et matrice de couverture
  ([SPEC-11](../docs/specs/SPEC-11-couverture-api-phases.md)) sont mis à
  jour dans le même changement que le code qui modifie la couverture.
- Une branche et une PR par phase ; le merge est réservé à Nicolas, et
  la phase suivante ne démarre qu'après sa validation.
