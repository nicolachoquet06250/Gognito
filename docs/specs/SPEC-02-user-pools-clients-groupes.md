# SPEC-02 — User pools, clients d'application, groupes

- **Statut** : Phase 1 : lecture/seed ; CRUD admin en phase 2
- **Phases** : 1 (lecture/seed) puis 2 (CRUD complet)

## 1. Modèle

```mermaid
erDiagram
    USER_POOL ||--o{ APP_CLIENT : contient
    USER_POOL ||--o{ USER : contient
    USER_POOL ||--o{ GROUP : contient
    USER }o--o{ GROUP : "membre de"
    USER_POOL {
        string id "eu-west-3_xxxx"
        string name
        string region
        json password_policy
        string mfa_configuration "OFF | OPTIONAL | ON"
        json attribute_schema
    }
    APP_CLIENT {
        string id
        string name
        string secret_hash "jamais exposé en clair après création"
        json explicit_auth_flows
        int access_token_validity
        int id_token_validity
        int refresh_token_validity
    }
    USER {
        string sub "UUID"
        string username
        string status "UNCONFIRMED | CONFIRMED | FORCE_CHANGE_PASSWORD | RESET_REQUIRED"
        bool enabled
        json attributes
    }
    GROUP {
        string name
        string description
        int precedence
    }
```

## 2. Exigences

- **EX-02-1** — Plusieurs pools coexistent, isolés : un utilisateur,
  groupe ou client d'un pool n'existe pas dans un autre. (C'est un écart
  connu de cognito-local, à ne pas reproduire.)
- **EX-02-2** — Chaque pool a sa propre paire de clés de signature JWT et
  son JWKS (SPEC-04).
- **EX-02-3** — Politique de mot de passe par pool : longueur minimale,
  majuscule/minuscule/chiffre/symbole requis, validité du mot de passe
  temporaire (SPEC-06).
- **EX-02-4** — Configuration MFA par pool : `OFF`, `OPTIONAL`, `ON`
  (SPEC-05).
- **EX-02-5** — Schéma d'attributs : attributs standard Cognito
  (`email`, `name`, `phone_number`, …) et attributs personnalisés
  `custom:*` (phase 3 pour `AddCustomAttributes`).
- **EX-02-6** — Client d'application : secret optionnel, flux
  d'authentification explicites autorisés (`ALLOW_USER_PASSWORD_AUTH`,
  `ALLOW_REFRESH_TOKEN_AUTH`, `ALLOW_USER_SRP_AUTH`,
  `ALLOW_ADMIN_USER_PASSWORD_AUTH`…), durées de validité des jetons
  configurables par client.
- **EX-02-7** — Un flux non autorisé sur le client est refusé comme le
  vrai service (`InvalidParameterException` / `NotAuthorizedException`
  selon le cas documenté par test).
- **EX-02-8** — Groupes : nom, description, précédence ; appartenance
  reflétée dans le claim `cognito:groups` des jetons émis après
  l'ajout (SPEC-04). Cas de référence : `super-admin`, `support`,
  `finance` d'ArduinoBlock Studio.
- **EX-02-9** — Opérations phase 2 : `CreateUserPool`,
  `DescribeUserPool`, `UpdateUserPool`, `DeleteUserPool`,
  `ListUserPools`, `CreateUserPoolClient`, `DescribeUserPoolClient`,
  `UpdateUserPoolClient`, `DeleteUserPoolClient`,
  `ListUserPoolClients`, `CreateGroup`, `GetGroup`, `UpdateGroup`,
  `DeleteGroup`, `ListGroups`, `ListUsersInGroup`,
  `AdminAddUserToGroup`, `AdminRemoveUserFromGroup`,
  `AdminListGroupsForUser`, `GetUserPoolMfaConfig`,
  `SetUserPoolMfaConfig`.
- **EX-02-10** — En phase 1, pools/clients/groupes peuvent n'exister que
  via le seed (SPEC-08) ; les opérations de lecture ci-dessus arrivent
  au plus tard en phase 2.

## 3. Critères d'acceptation

- Deux pools seedés avec le même email d'utilisateur restent indépendants
  (connexion, groupes, jetons).
- Un jeton émis pour un membre de `super-admin` contient
  `"cognito:groups": ["super-admin"]` ; après retrait du groupe, les
  nouveaux jetons ne le contiennent plus.
