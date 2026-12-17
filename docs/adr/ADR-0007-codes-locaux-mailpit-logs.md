# ADR-0007 — Codes livrés en local : logs, Mailpit, `/_dev` optionnel

- **Statut** : Décidé (Nicolas, 2026-12-17)
- **Date** : 2026-12-17

## Contexte

Confirmation d'inscription, réinitialisation de mot de passe, SMS MFA
simulé : le vrai Cognito envoie des codes par email/SMS. En local, il
faut les récupérer facilement — à la main pendant le développement, et
automatiquement dans les tests — sans jamais envoyer de vrai message.

## Décision

Trois canaux de livraison locale, combinables par configuration
(SPEC-08, EX-08-4) :

1. **Logs structurés** : toujours actifs, code visible dans la sortie du
   conteneur.
2. **SMTP vers Mailpit** (ou équivalent local) : l'email de confirmation
   arrive dans une vraie boîte locale, parcours fidèle à la production.
3. **Endpoint dev `GET /_dev/codes`** : pour les tests automatisés,
   **désactivé par défaut**, avertissement au démarrage quand actif.

Les codes eux-mêmes restent de vrais codes : aléatoires, expirants,
limités en tentatives, stockés hachés.

```mermaid
flowchart LR
    E[Événement : confirmation / reset / SMS simulé] --> C[Code 6 chiffres<br/>haché en base, expiration]
    C --> L[Logs structurés<br/>toujours]
    C --> M[SMTP → Mailpit<br/>si configuré]
    C --> D["GET /_dev/codes<br/>si activé explicitement"]
    L --> Dev[Développeur]
    M --> Dev
    D --> Tests[Tests automatisés]
```

## Alternatives écartées

- **Code fixe `123456`** (mode dev factice de certaines applications) : ne prouve
  rien et habitue à un comportement faux ; refusé comme défaut. Un mode
  « code fixe » explicite pour tests déterministes reste possible en
  option de configuration, jamais par défaut.
- **Vrai envoi email/SMS** : contraire au local uniquement (SPEC-10).

## Conséquences

- Le parcours manuel ressemble à la production (Mailpit) tout en restant
  hors réseau.
- `/_dev/codes` est une surface sensible : garde-fous SPEC-10.
