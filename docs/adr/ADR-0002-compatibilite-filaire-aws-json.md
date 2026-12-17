# ADR-0002 — Compatibilité filaire AWS JSON 1.1 stricte

- **Statut** : Décidé (Nicolas, 2026-12-17)
- **Date** : 2026-12-17

## Contexte

La valeur du clone est le **drop-in** : SDK AWS, AWS CLI et clients HTTP
bruts (ArduinoBlock Studio) doivent fonctionner en changeant uniquement
l'endpoint. Toute « API REST propre » à nous casserait cette promesse.

## Décision

Reproduire le protocole Cognito User Pools tel quel (SPEC-01) :
`POST /`, `Content-Type: application/x-amz-json-1.1`,
`X-Amz-Target: AWSCognitoIdentityProviderService.<Opération>`, champs et
erreurs (`__type`) identiques. Les surfaces propres au local (JWKS,
healthcheck, `/_dev/*`) vivent sur des chemins séparés et ne polluent
jamais les réponses du protocole.

```mermaid
sequenceDiagram
    participant Client as SDK AWS / CLI / client HTTP brut
    participant Clone as Clone (POST /)
    participant Dom as Domaine
    Client->>Clone: POST / — X-Amz-Target: …Service.InitiateAuth
    Clone->>Clone: dispatch par opération, validation du corps
    Clone->>Dom: InitiateAuth(clientId, flux, paramètres)
    alt succès
        Dom-->>Clone: jetons ou challenge
        Clone-->>Client: 200 {AuthenticationResult | ChallengeName, Session}
    else erreur métier
        Dom-->>Clone: erreur typée (ex. NotAuthorized)
        Clone-->>Client: 400 {__type: NotAuthorizedException, message}
    else opération non implémentée
        Clone-->>Client: 400 {__type: NotImplementedException, message: opération}
    end
```

## Alternatives écartées

- **API REST/JSON maison plus simple** : obligerait chaque client à
  écrire un adaptateur local, exactement ce qu'on veut éviter.
- **Compatibilité partielle « suffisante »** : c'est le positionnement de
  cognito-local ; notre différenciation est la fidélité (SPEC-00).

## Conséquences

- Le routeur est une table opération → handler (ADR-0011) ; ajouter une
  opération = ajouter une ligne et un handler testé.
- Les tests de conformité portent sur les formes filaires exactes
  (SPEC-12).
