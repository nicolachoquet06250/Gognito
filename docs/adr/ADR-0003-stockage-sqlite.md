# ADR-0003 — Stockage SQLite fichier unique, mode éphémère

- **Statut** : Décidé (Nicolas, 2026-12-17)
- **Date** : 2026-12-17

## Contexte

Le clone doit persister pools, utilisateurs, groupes, sessions et jetons
entre redémarrages Docker (volume), mais aussi pouvoir démarrer vierge
pour les tests. Pas de serveur de base de données à administrer en local.

## Décision

- **SQLite**, un seul fichier, via un driver **pur Go** (pas de CGO, pour
  garder le binaire statique de l'ADR-0001).
- Deux modes par configuration : fichier sur volume (persistant) ou base
  en mémoire/temporaire (éphémère, tests/CI).
- Schéma versionné, migrations au démarrage ; accès via une interface de
  stockage dans le domaine (ADR-0011) pour garder les tests unitaires
  sans base.
- Les clés de signature JWT des pools vivent dans la même base
  (SPEC-10, EX-10-6).

```mermaid
erDiagram
    POOLS ||--o{ CLIENTS : ""
    POOLS ||--o{ USERS : ""
    POOLS ||--o{ GROUPS : ""
    USERS }o--o{ GROUPS : "user_groups"
    USERS ||--o{ REFRESH_TOKENS : "hachés, révocables"
    USERS ||--o{ CHALLENGE_SESSIONS : "opaques, courte durée"
    USERS ||--o{ CODES : "confirmation / reset, hachés"
    POOLS ||--|| SIGNING_KEYS : "RSA par pool"
    POOLS {
        string id PK
    }
    USERS {
        string sub PK
        string username
        string password_hash
    }
    CLIENTS {
        string id PK
        string secret_hash
    }
```

## Alternatives écartées

- **Tout en mémoire** : simple, mais perd les comptes entre
  redémarrages ; inacceptable pour un usage compose quotidien.
- **PostgreSQL/MySQL externe** : contredit « un conteneur et ça marche ».
- **Fichiers JSON par pool** (choix cognito-local) : concurrences et
  requêtes (ListUsers, filtres) vite pénibles ; SQLite les donne
  gratuitement.

## Conséquences

- Sauvegarde = copie d'un fichier ; reset = suppression du fichier ou
  mode éphémère.
- Le driver pur Go alourdit un peu le binaire : acceptable.
