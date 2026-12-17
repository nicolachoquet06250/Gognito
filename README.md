# Clone de Cognito en Go

Clone d'Amazon Cognito codé en **Go**, avec les mêmes fonctionnalités,
pour le **développement local uniquement**, dockerisable, avec une
**IHM web Vue 3 intégrée au binaire final** — moderne et épurée, mais
complète et humainement compréhensible.

> Nom du projet : **Gognito**.

## État du projet

Phase **specs, architecture, planification et maquette** — pas encore de
code produit.

- [`docs/`](docs/README.md) — 14 spécifications fonctionnelles
  (SPEC-00 à SPEC-13) et 13 décisions d'architecture (ADR-0001 à
  ADR-0013), chacune avec diagramme Mermaid.
- [`planification/`](planification/README.md) — 5 phases, 24 lots,
  83 fonctionnalités, 311 tâches ; [kanban](planification/KANBAN.md) et
  [ordre d'implémentation](planification/ORDRE-IMPLEMENTATION.md)
  générés par [`scripts/kanban.py`](scripts/kanban.py).
- [`web/`](web/README.md) — maquette navigable de l'IHM en Vue 3 +
  TypeScript + Vite (données d'exemple, thèmes clair/sombre).

## Objectif

Tester une application qui dépend de Cognito (cas de référence :
ArduinoBlock Studio SaaS) contre un émulateur local fidèle : même
protocole AWS JSON 1.1, mêmes erreurs, vrais JWT RS256 vérifiables via
JWKS, TOTP réel, groupes dans les jetons, seed déclaratif YAML, image
Docker unique — sans compte AWS, sans réseau, sans mode dev factice.

Ce n'est **pas** un service d'authentification de production : ne pas
exposer, ne pas utiliser en production (voir
[SPEC-10](docs/specs/SPEC-10-securite-limites-non-objectifs.md)).
