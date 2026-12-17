# ADR-0001 — Go, bibliothèque standard d'abord, binaire unique

- **Statut** : Décidé pour Go (Nicolas, 2026-12-17) ; Proposé pour « stdlib d'abord »
- **Date** : 2026-12-17

## Contexte

Le clone doit démarrer vite, tourner partout (poste de dev, CI, Docker),
et rester simple à auditer : c'est un service d'authentification, même
local. Nicolas a décidé le langage : **Go**.

## Décision

- Go, un seul binaire statique (`CGO_ENABLED=0`), aucun runtime requis.
- Bibliothèque standard d'abord : `net/http` pour le serveur, `crypto/*`
  pour RSA/HMAC/TOTP, `encoding/json` pour le protocole. Une dépendance
  externe n'entre que si elle évite de réimplémenter un standard
  délicat (driver SQLite pur Go, Argon2id via `golang.org/x/crypto`,
  YAML pour le seed) — chacune justifiée dans l'ADR concerné.
- Aucun framework web : le protocole est un endpoint unique dispatché
  par `X-Amz-Target` (ADR-0002), un routeur maison de quelques dizaines
  de lignes suffit.

```mermaid
flowchart LR
    subgraph Binaire["Binaire unique (statique)"]
        HTTP["net/http<br/>endpoint unique + JWKS + healthz"]
        DOM["Domaine<br/>pools, utilisateurs, auth, MFA"]
        CRY["crypto stdlib<br/>RSA, HMAC, TOTP"]
        HTTP --> DOM --> CRY
    end
    Binaire -->|tourne tel quel| Hote["Poste de dev"]
    Binaire -->|image scratch| Docker["Docker / compose"]
    Binaire -->|service éphémère| CI["CI / tests e2e"]
```

## Alternatives écartées

- **Node/TypeScript** : écarté par la décision de Nicolas ; de plus
  cognito-local occupe déjà ce créneau.
- **Framework Go (Gin, Echo…)** : surface et dépendances inutiles pour
  un endpoint unique au protocole figé.

## Conséquences

- Image Docker minuscule (ADR-0008), démarrage quasi instantané,
  cross-compilation triviale (amd64/arm64).
- Le travail de fidélité porte sur le domaine et le protocole, pas sur
  l'infrastructure.
