# ADR-0011 — Architecture modulaire : protocole → domaine → stockage

- **Statut** : Décidé (Nicolas, 2026-12-17)
- **Date** : 2026-12-17

## Contexte

Le clone a trois surfaces (protocole AWS, IHM web, seed/configuration)
qui doivent partager exactement les mêmes règles métier, et un domaine
testable sans HTTP ni base (SPEC-12).

## Décision

Architecture en couches, dépendances vers l'intérieur :

- **Protocole** : dispatch `X-Amz-Target`, (dé)sérialisation AWS JSON,
  traduction des erreurs du domaine en `__type` AWS.
- **IHM** : API interne `/_ui/api/*` + assets Vue embarqués (ADR-0013),
  consomme les mêmes services du domaine.
- **Domaine** : pools, utilisateurs, authentification, MFA, jetons,
  codes — règles métier pures, horloge et générateur aléatoire
  injectables.
- **Stockage** : interface unique, implémentation SQLite (ADR-0003) et
  implémentation mémoire pour les tests.

```mermaid
flowchart TB
    subgraph Surfaces
        AWS["Protocole AWS JSON 1.1<br/>POST /"]
        UI["IHM Vue 3 embarquée<br/>/ui/ + /_ui/api/*"]
        SEED["Seed YAML<br/>au démarrage"]
    end
    subgraph Domaine["Domaine (règles métier, testable seul)"]
        POOLS[Pools / clients / groupes]
        AUTH[Authentification / challenges]
        MFA[MFA TOTP]
        TOKENS[Jetons JWT / refresh / révocation]
        CODES[Codes confirmation / reset]
    end
    subgraph Infra["Infrastructure"]
        DB[("SQLite / mémoire<br/>interface de stockage")]
        KEYS[Clés RSA par pool]
        MAIL[Livraison locale<br/>logs / Mailpit]
    end
    AWS --> Domaine
    UI --> Domaine
    SEED --> Domaine
    Domaine --> DB
    Domaine --> KEYS
    Domaine --> MAIL
```

## Alternatives écartées

- **Handlers HTTP contenant la logique** : duplication entre protocole
  AWS et IHM, tests lents et fragiles.
- **Micro-services** : absurde pour un binaire local unique.

## Conséquences

- Ajouter une opération AWS = un handler mince + un service du domaine
  déjà testé.
- L'IHM ne peut pas diverger du protocole : mêmes services, mêmes
  règles.
