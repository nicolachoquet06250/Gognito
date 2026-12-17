# Clone de Cognito en Go

Clone d'Amazon Cognito codé en **Go**, avec les mêmes fonctionnalités,
pour le **développement local uniquement**, dockerisable, avec une
**IHM web Vue 3 intégrée au binaire final** — moderne et épurée, mais
complète et humainement compréhensible.

> Nom du projet : **Gognito**.

## État du projet

**Phase 0 — Cadrage et fondations** en cours : squelette Go du binaire
unique, IHM Vue 3 embarquée via `go:embed` et servie sur `/ui/`,
`GET /healthz`, erreur d'opération inconnue au format AWS. Les
opérations Cognito arrivent en phase 1 (MVP drop-in).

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

## Commandes

```bash
bash scripts/build.sh   # front Vue 3 + binaire Go -> bin/gognito
./bin/gognito           # http://localhost:9229/ui/ (port : -port ou GOGNITO_PORT)
bash scripts/dev.sh     # Go + Vite en rechargement à chaud (proxy /healthz, /_ui)
bash scripts/test.sh    # go vet + tests Go, typecheck front, liens docs
bash scripts/docker.sh  # image Docker multi-étapes (scratch)
python3 scripts/kanban.py demarrer|terminer|rouvrir <ID de tâche>
```

Exemple compose avec Mailpit : `compose.exemple.yml`.
Conventions de travail : [AGENTS.md](AGENTS.md) — une branche et une PR
par phase, merge réservé à Nicolas, kanban à jour à chaque tâche.
