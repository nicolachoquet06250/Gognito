# Conformité SDK AWS Go v2 — endpoint seul changé

Bibliothèque : **aws-sdk-go-v2 v1.51.0**,
**service/cognitoidentityprovider v1.82.1** (module Go séparé,
`go.mod` propre). Le client officiel parle à Gognito en ne changeant
que `BaseEndpoint` ; credentials factices (SigV4 signé par le SDK,
accepté sans vérification côté Gognito, ADR-0009).

## Prérequis

Gognito lancé avec les codes dev activés (le test lit le code de
confirmation comme il lirait l'email AWS) ; le seed n'est pas requis,
le test crée son pool/client/utilisateur avec un suffixe unique
(rejouable) :

```bash
bash scripts/build.sh
COGNITO_LOCAL_DB=:memory: COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml \
  COGNITO_LOCAL_DEV_CODES=on ./bin/gognito
```

## Lancement

```bash
cd tests/conformance/awssdk
go mod tidy   # réseau requis la première fois
go run .
```

Variable optionnelle : `GOGNITO_ENDPOINT` (défaut
`http://127.0.0.1:9229`).

## Ce qui est vérifié

`CreateUserPool` (email comme username, MFA `OPTIONAL`) →
`CreateUserPoolClient` sans secret → `SignUp` → code via
`GET /_dev/codes` → `ConfirmSignUp` → `InitiateAuth`
`USER_PASSWORD_AUTH` → `GetUser` (email cohérent) → `CreateGroup` →
`AdminAddUserToGroup` → `AdminListGroupsForUser`.

## Résultat

✅ Succès le 2026-12-17 contre Gognito 0.5.0 (`go mod tidy` réseau OK,
`go vet` propre). Aucun écart constaté sur cette suite ; les IDs
générés (pool/client) contiennent `-`/`_`, sans effet sur ce parcours
(voir l'écart SRP dans `../README.md`).
