# ADR-0005 — Sessions de challenge et refresh tokens opaques révocables

- **Statut** : Décidé (Nicolas, 2026-12-17)
- **Date** : 2026-12-17

## Contexte

Cognito enchaîne les challenges (MFA, nouveau mot de passe, SRP) via un
paramètre `Session` opaque, et émet des refresh tokens révocables
(`GlobalSignOut`, `RevokeToken`). Reproduire ces comportements exige un
état serveur, pas de simples JWT autoportés.

## Décision

- **Sessions de challenge** : identifiant opaque aléatoire (≥ 128 bits),
  stocké haché, lié à (pool, client, utilisateur, challenge attendu,
  tentatives), durée de vie courte configurable (défaut 3 min),
  consommée au succès.
- **Refresh tokens** : opaques aléatoires, stockés hachés, liés à
  (utilisateur, client), expiration configurable (défaut 30 jours),
  révocables unitairement et en masse.
- Les JWT id/access restent autoportés et valides jusqu'à expiration,
  comme le vrai Cognito (EX-04-11) : la révocation agit sur le
  renouvellement, pas rétroactivement.

```mermaid
stateDiagram-v2
    [*] --> ChallengeEnAttente: InitiateAuth (MFA / NEW_PASSWORD / SRP)
    ChallengeEnAttente --> JetonsEmis: RespondToAuthChallenge OK
    ChallengeEnAttente --> ChallengeEnAttente: code faux (tentatives limitées)
    ChallengeEnAttente --> Expiree: durée de vie écoulée
    JetonsEmis --> JetonsEmis: REFRESH_TOKEN_AUTH
    JetonsEmis --> Revoque: GlobalSignOut / RevokeToken / DeleteUser
    Revoque --> [*]: refresh refusé
    Expiree --> [*]
```

## Alternatives écartées

- **Session de challenge encodée en JWT** : plus simple, mais
  révocation et limite de tentatives impossibles à garantir.
- **Refresh token = JWT longue durée** : `GlobalSignOut` ne pourrait pas
  révoquer, contrairement au vrai service.

## Conséquences

- Un peu d'état en base (ADR-0003), nettoyé à expiration.
- Les tests d'expiration utilisent l'horloge injectable (EX-12-7).
