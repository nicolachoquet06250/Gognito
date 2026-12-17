# ADR-0009 — Appels admin SigV4 acceptés, non vérifiés par défaut

- **Statut** : Décidé (Nicolas, 2026-12-17)
- **Date** : 2026-12-17

## Contexte

Dans le vrai Cognito, les opérations d'administration
(`CreateUserPool`, `AdminCreateUser`…) sont authentifiées par IAM :
requêtes signées SigV4. En local, exiger de vraies credentials AWS
contredirait l'objectif ; mais refuser les requêtes signées casserait
l'AWS CLI et les SDK, qui signent toujours.

## Décision

- Les requêtes signées SigV4 sont **acceptées et parsées**, mais la
  signature n'est **pas vérifiée par défaut** : n'importe quelles
  credentials de test (`test`/`test`) fonctionnent.
- Option de configuration pour vérifier une paire access key / secret
  locale, pour les équipes qui veulent tester aussi ce chemin.
- Conséquence assumée et documentée : quiconque atteint le port peut
  administrer les pools locaux (SPEC-10, EX-10-1) — écoute locale par
  défaut, avertissement au démarrage, IHM comprise (ADR-0013).

```mermaid
flowchart TD
    R[Requête entrante] --> T{Type d'opération}
    T -->|Publique : SignUp, InitiateAuth…| P[Vérifications métier<br/>SecretHash, jetons, sessions]
    T -->|Admin : CreateUserPool, AdminCreateUser…| S{Signature SigV4 présente ?}
    S -->|oui| V{Vérification activée<br/>par configuration ?}
    S -->|non| A[Accepté en local<br/>log d'avertissement discret]
    V -->|non, défaut| A
    V -->|oui| K{Credentials locales valides ?}
    K -->|oui| A
    K -->|non| E[Erreur d'authentification AWS]
    P --> D[Domaine]
    A --> D
```

## Alternatives écartées

- **Vérifier SigV4 contre de vraies credentials AWS** : réseau, compte
  AWS, contraire au local uniquement.
- **Refuser les requêtes signées** : casse CLI et SDK, donc le drop-in.

## Conséquences

- Les scripts de provisioning AWS CLI fonctionnent tels quels en local.
- La frontière de confiance est le port réseau, pas l'identité :
  documenté partout où c'est pertinent.
