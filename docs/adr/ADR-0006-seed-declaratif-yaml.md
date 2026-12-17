# ADR-0006 — Seed déclaratif YAML idempotent

- **Statut** : Décidé (Nicolas, 2026-12-17)
- **Date** : 2026-12-17

## Contexte

En local, on veut démarrer avec pool, client, groupes et utilisateurs de
test déjà en place, versionnés avec le projet client — sans script de
provisioning à rejouer, et sans comptes de démonstration codés en dur
dans l'application (le mode dev factice actuel d'ArduinoBlock).

## Décision

- Fichier **YAML** optionnel chargé au démarrage (SPEC-08 pour le
  format), appliqué de façon **idempotente** : créer ce qui manque, ne
  pas écraser ce qui existe, sauf `reset: true` explicite.
- IDs de pool/client imposables dans le seed pour un `.env` client
  stable.
- Le seed est une surface **locale** : il n'existe pas dans le protocole
  AWS et n'est jamais exposé par l'API.

```mermaid
flowchart TD
    A[Démarrage] --> B{Seed fourni ?}
    B -->|non| C[Base telle quelle<br/>provisioning par API Admin]
    B -->|oui| D[Lecture + validation du YAML]
    D --> E{reset: true ?}
    E -->|oui| F[Vider puis appliquer]
    E -->|non| G[Appliquer idempotent :<br/>créer le manquant, préserver l'existant]
    F --> H[Pools, clients, groupes, utilisateurs prêts]
    G --> H
    C --> H
    H --> I[Serveur HTTP prêt + healthz vert]
```

## Alternatives écartées

- **Provisioning uniquement par API Admin** : fidèle à AWS, mais chaque
  projet client doit écrire et maintenir son script ; le seed reste
  possible en plus, pas à la place (phase 2).
- **Seed en JSON** : moins lisible pour un fichier édité à la main avec
  commentaires ; YAML gagne pour cet usage.
- **Variables d'environnement pour les utilisateurs** : illisible dès
  deux comptes.

## Conséquences

- Une dépendance YAML (justifiée, ADR-0001) et une validation stricte du
  fichier avec messages d'erreur clairs au démarrage.
- Les mots de passe du seed sont des mots de passe de test en clair dans
  le fichier de l'utilisateur : avertissement documenté (EX-08-7).
