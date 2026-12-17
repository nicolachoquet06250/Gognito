# SPEC-03 — Inscription, confirmation, attributs

- **Statut** : Phase 1 implémentée (attributs avancés en phase 3)
- **Phases** : 1 (inscription/confirmation), 3 (attributs avancés)

## 1. Parcours de référence

```mermaid
sequenceDiagram
    participant App
    participant Clone as Clone Cognito (local)
    participant Dev as Logs / Mailpit / _dev
    App->>Clone: SignUp(ClientId, Username=email, Password, UserAttributes)
    Clone-->>App: UserSub, UserConfirmed=false, CodeDeliveryDetails
    Clone->>Dev: code de confirmation (6 chiffres)
    App->>Clone: ConfirmSignUp(Username, ConfirmationCode)
    Clone-->>App: {} (utilisateur CONFIRMED)
    App->>Clone: InitiateAuth(USER_PASSWORD_AUTH)
    Clone-->>App: AuthenticationResult (jetons) ou challenge MFA
```

## 2. Exigences

- **EX-03-1** — `SignUp` crée un utilisateur `UNCONFIRMED`, génère un
  `sub` UUID stable, stocke les attributs fournis, applique la politique
  de mot de passe du pool (`InvalidPasswordException`) et refuse un
  doublon (`UsernameExistsException`).
- **EX-03-2** — Username = email ou nom d'utilisateur selon la
  configuration du pool ; normalisation de casse documentée et testée
  (le client applicatif envoie l'email en minuscules).
- **EX-03-3** — Code de confirmation : 6 chiffres, durée de validité
  configurable (défaut 24 h comme Cognito), nombre de tentatives limité,
  livraison locale selon SPEC-08 (logs, Mailpit, `/_dev`).
- **EX-03-4** — `ConfirmSignUp` : code correct → `CONFIRMED` ; code faux
  → `CodeMismatchException` ; code expiré → `ExpiredCodeException` ;
  utilisateur déjà confirmé → comportement du vrai service, figé par
  test.
- **EX-03-5** — `ResendConfirmationCode` régénère un code et invalide le
  précédent, avec limitation de débit locale (SPEC-10).
- **EX-03-6** — Connexion d'un utilisateur non confirmé →
  `UserNotConfirmedException`.
- **EX-03-7** — `GetUser` (jeton d'accès) renvoie attributs, statut et
  `UserMFASettingList` (utilisé par les applications clientes pour savoir si le TOTP
  est actif).
- **EX-03-8** — Phase 3 : `UpdateUserAttributes`,
  `DeleteUserAttributes`, `GetUserAttributeVerificationCode`,
  `VerifyUserAttribute`, attributs `custom:*`, alias (email/téléphone
  comme identifiants de connexion).
- **EX-03-9** — `DeleteUser` (jeton d'accès) supprime le compte et
  révoque ses jetons de rafraîchissement.

## 3. Critères d'acceptation

- Parcours complet inscription → code lu dans les logs/Mailpit →
  confirmation → connexion, sans aucun appel réseau externe.
- Les trois erreurs de confirmation (mauvais code, code expiré, doublon)
  sont reproduites avec les bons `__type`.
