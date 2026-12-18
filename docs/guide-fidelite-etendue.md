# Guide — fidélité étendue (phase 3, 0.4.0)

Plus de trou sur le User Pools cœur. Tout reste **local** : aucun SMS ni
email réel, codes dans les logs, l'IHM « Codes locaux » et Mailpit.

## Attributs et alias
- `UpdateUserAttributes` / `DeleteUserAttributes` avec jeton d'accès ;
  email/téléphone modifiés repassent non vérifiés et reçoivent un code
  local (`GetUserAttributeVerificationCode` / `VerifyUserAttribute`).
- `AddCustomAttributes` déclare des `custom:*` (String/Number/Boolean/
  DateTime, mutabilité, contraintes) ; valeurs validées à l'inscription
  et en admin, présentes dans `GetUser` et les claims du jeton d'identité.
- Alias : `AliasAttributes`/`UsernameAttributes` du pool autorisent la
  connexion par email ou téléphone en plus du username.
- Prévention d'énumération (`PreventUserExistenceErrors: ENABLED` côté
  client ou `preventEnumeration` côté pool/seed) : connexion, inscription
  et mot de passe oublié répondent de façon indistinguable.

## SMS MFA simulé et choix du facteur
`SetUserMFAPreference` accepte `SMSMfaSettings` en plus du TOTP. À la
connexion : challenge `SMS_MFA` (code local type `sms`), ou
`SELECT_MFA_TYPE` si TOTP et SMS coexistent sans préférence
(`ANSWER` = `SMS_MFA` ou `SOFTWARE_TOKEN_MFA`).

## Refresh : rotation et GetTokensFromRefreshToken
`RefreshTokenRotation: {Feature: ENABLED}` sur le client : chaque
renouvellement révoque l'ancien refresh et en émet un nouveau.
`GetTokensFromRefreshToken` est la variante moderne de l'opération.

## Appareils de confiance
Pool avec `DeviceConfiguration` : la connexion renvoie
`NewDeviceMetadata`, puis `ConfirmDevice` (+ verifier SRP optionnel),
`UpdateDeviceStatus` remembered/not_remembered, `ListDevices`,
`GetDevice`, `ForgetDevice` et variantes admin. Un appareil remembered
contourne le MFA ; avec `ChallengeRequiredOnNewDevice`, le challenge
`DEVICE_SRP_AUTH` → `DEVICE_PASSWORD_VERIFIER` prouve l'appareil.

## Import CSV (S3 simulé)
`GetCSVHeader`, `CreateUserImportJob`, `Start/Stop/Describe/List`.
Pas de S3 réel : le CSV est fourni par l'extension locale `CsvContent`,
par l'écran IHM « Fonctions avancées », ou déposé en `PUT` sur l'URL
pré-signée simulée `/_local/import-upload/{jobId}`. Traitement
synchrone, rapport d'erreurs par ligne (`ErreursLocales`, extension
locale), comptes importés en `FORCE_CHANGE_PASSWORD` avec invitation
locale. Un job resté `InProgress` après redémarrage redevient `Pending`.

## Tags, domaines, resource servers, identity providers
`TagResource`/`UntagResource`/`ListTagsForResource` sur l'ARN local du
pool (`arn:aws:cognito-idp:<région>:000000000000:userpool/<id>`).
Domaines, resource servers (scopes présents dans l'access token via
`AllowedOAuthScopes` du client) et identity providers sont des CRUD
simulés stockés localement, sans fédération réelle (phase 4).

## Robustesse
- Limite de débit par opération et IP : `COGNITO_LOCAL_RATE_LIMIT`
  (défaut 600/min, `0` désactive pour les tests de charge) →
  `TooManyRequestsException`.
- Pagination des `List*` bornée à 60, filtres `ListUsers` validés.
- Fuzz du protocole : corps malformés → erreurs AWS propres, jamais de
  panic ni de 500 (`FuzzDispatch`, `go test -fuzz=FuzzDispatch`).
- Charge locale mesurée : `bash examples/charge.sh <base> <clientId>`.

## Écarts assumés
SigV4 non vérifié (ADR-0009), suppression de pool en cascade immédiate,
entités JSON en SQLite, import synchrone (pas de file S3/CloudWatch),
domaine/IdP sans effet réseau, libellés backend en français dans l'IHM EN.
