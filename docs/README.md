# Clone de Cognito en Go — documentation

> **Nom : Gognito** (validé par Nicolas le 2026-12-17, dépôt public).
> Clone d'Amazon Cognito codé en Go, avec les mêmes fonctionnalités,
> **pour le développement local uniquement**, dockerisable.
> Projet annoncé par Nicolas le 2026-12-17. Phase actuelle : **phase 5
> consolidation** (0.6.0, conformité externe prouvée).

## Principe directeur

Le produit est un **émulateur local fidèle** de Cognito User Pools : une
application qui parle au vrai Cognito (SDK AWS, ou appels HTTP bruts comme
le client Nuxt d'ArduinoBlock Studio) doit pouvoir pointer son endpoint
vers ce service local **sans changer son code**, et observer les mêmes
réponses, les mêmes erreurs, les mêmes jetons JWT vérifiables via JWKS,
les mêmes challenges MFA.

Ce n'est **pas** un service d'authentification de production : pas
d'exposition Internet, pas de haute disponibilité, pas de conformité. Les
garde-fous correspondants sont spécifiés dans
[SPEC-10](specs/SPEC-10-securite-limites-non-objectifs.md).

## Organisation de la documentation

- [`specs/`](specs/README.md) — spécifications fonctionnelles
  (SPEC-00 à SPEC-13), avec identifiants d'exigences stables (`EX-…`).
- [`adr/`](adr/README.md) — décisions d'architecture (ADR-0001 à
  ADR-0013), chacune avec au moins un diagramme Mermaid.
- Guides : [administration](guide-administration.md),
  [fidélité étendue](guide-fidelite-etendue.md),
  [extensions](guide-extensions.md), [Docker](guide-docker.md),
  [acceptation ArduinoBlock](guide-acceptation-arduinoblock.md).

## Statuts

- **Décidé par Nicolas** : langage Go, développement local uniquement,
  dockerisable, objectif « mêmes fonctionnalités que Cognito », et une
  **IHM web Vue 3 intégrée au binaire final**, moderne et épurée mais
  complète et humainement compréhensible (SPEC-13, ADR-0013).
- **Décidé par Nicolas le 2026-12-17** : nom **Gognito**, périmètre
  User Pools d'abord, port 9229, seed YAML, endpoint dev `/_dev/codes`
  désactivé par défaut, dépôt public sous **licence MIT**, et
  l'ensemble des ADR-0001 à ADR-0013 (statut *Décidé*).

## Phases proposées (résumé)

| Phase | Contenu | Critère de sortie |
|---|---|---|
| 1 — MVP drop-in | Les 14 opérations utilisées par ArduinoBlock Studio + JWKS + seed + Docker + socle IHM Vue 3 | ArduinoBlock Studio SaaS fonctionne en local contre le clone, sans mode dev factice |
| 2 — Administration complète | Admin* , groupes, clients, pools (CRUD complet), `USER_SRP_AUTH`, `NEW_PASSWORD_REQUIRED`, IHM complète | Un script AWS CLI / SDK provisionne et administre tout localement, l'IHM aussi |
| 3 — Fidélité étendue | Attributs, appareils, politiques, import utilisateurs, tags, domaines (simulation locale) | Matrice de couverture SPEC-11 sans trou sur User Pools « cœur » |
| 4 — Extensions | Hosted UI / OAuth2-OIDC local, fédération simulée, triggers en webhooks, Identity Pools | Livrée (0.5.0) |
| 5 — Consolidation | Fermeture des tâches restantes, conformité externe (jose, OIDC, SDK AWS, Amplify), Docker/CI | Livrée (0.6.0), validations Nicolas/CI restantes documentées |

Le détail et la matrice opération par opération sont dans
[SPEC-11](specs/SPEC-11-couverture-api-phases.md).

## Décisions (2026-12-17)

Toutes les questions ouvertes initiales sont tranchées : nom Gognito,
User Pools d'abord, port 9229, seed YAML, `/_dev/codes` optionnel
désactivé par défaut, dépôt public, licence MIT.
