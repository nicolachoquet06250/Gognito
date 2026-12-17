# ADR-0008 — Image Docker scratch, compose d'exemple, port 9229

- **Statut** : Proposé (dockerisable : décidé par Nicolas)
- **Date** : 2026-12-17

## Contexte

Nicolas a décidé : **dockerisable**. L'usage visé est un service dans le
`docker-compose.yml` du projet client, à côté de l'application et de
Mailpit, démarré en une commande.

## Décision

- Image **scratch** (ou distroless si un besoin apparaît) contenant le
  binaire statique seul, utilisateur non-root, `HEALTHCHECK` sur
  `/healthz`.
- Port par défaut **9229** (convention cognito-local, déjà connue des
  développeurs Cognito), configurable par environnement.
- Compose d'exemple fourni avec seed monté en lecture seule et volume de
  données optionnel (SPEC-09).
- Le binaire reste utilisable hors Docker avec la même configuration.

```mermaid
flowchart TB
    subgraph Compose["docker compose du projet client"]
        App["Application cliente<br/>(ex. Nuxt ArduinoBlock)"]
        Clone["Clone Cognito<br/>:9229 — image scratch"]
        Mail["Mailpit<br/>:8025 / :1025"]
        Seed["cognito-seed.yaml<br/>(lecture seule)"]
        Vol[("Volume données<br/>SQLite")]
        App -->|endpoint local| Clone
        Clone -->|codes par SMTP| Mail
        Seed --> Clone
        Clone --- Vol
    end
    Dev["Développeur / tests"] -->|localhost:9229| Clone
    Dev -->|localhost:8025| Mail
```

## Alternatives écartées

- **Image Alpine avec shell** : plus lourde, surface d'attaque et de
  maintenance inutile pour un binaire statique.
- **Port 4566 (convention LocalStack)** : ce clone n'est pas un
  émulateur AWS généraliste ; 9229 signale « Cognito local ».

## Conséquences

- Debug dans le conteneur = logs et endpoints, pas de shell : assumé.
- Publication d'image multi-arch seulement si le projet devient public
  (question ouverte).
