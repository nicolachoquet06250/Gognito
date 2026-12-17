# Conformité aws-amplify v6 — Auth (SRP + MFA TOTP)

Bibliothèque : **aws-amplify 6.22.3** (Node 24, sans navigateur).
Seule adaptation locale : `userPoolEndpoint` dans la config Amplify
(prévu pour les endpoints custom) pointe sur Gognito ; Amplify émet
alors un avertissement « custom endpoint », normal.

## Prérequis

Gognito lancé avec les codes dev activés ; le test crée son
pool/client via l'API Admin (client public sans secret, flux
`ALLOW_USER_SRP_AUTH` + `ALLOW_REFRESH_TOKEN_AUTH`, comme l'exige
Amplify), suffixe unique, rejouable :

```bash
bash scripts/build.sh
COGNITO_LOCAL_DB=:memory: COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml \
  COGNITO_LOCAL_DEV_CODES=on ./bin/gognito
```

## Lancement

```bash
cd tests/conformance/amplify
npm install
node index.mjs        # ou : npm test
```

Variable optionnelle : `GOGNITO_ENDPOINT` (défaut
`http://127.0.0.1:9229`).

## Ce qui est vérifié

1. `signUp` → `CONFIRM_SIGN_UP`, code lu via `/_dev/codes`,
   `confirmSignUp` complet.
2. `signIn` **SRP** (flux par défaut d'Amplify) → `isSignedIn`.
3. `fetchAuthSession` (id + access tokens, `userSub`),
   `fetchUserAttributes` (email).
4. MFA TOTP de bout en bout : `setUpTOTP` → `verifyTOTPSetup`
   (code RFC 6238 calculé dans le test) → `updateMFAPreference`
   `PREFERRED` → `signOut` → `signIn` →
   `CONFIRM_SIGN_IN_WITH_TOTP_CODE` → `confirmSignIn` → session.

## Écart de fidélité constaté (important)

⚠️ **Les IDs de pool générés par Gognito peuvent contenir `_` dans le
suffixe** (ex. `eu-west-3_7fA-9G_2`), alors qu'AWS n'émet que de
l'alphanumérique. Amplify extrait le nom de pool SRP par
`userPoolId.split('_')[1]` (`handlePasswordVerifierChallenge`) : avec
un second `_`, son identité SRP (`7fA-9G`) diffère de celle du serveur
(`7fA-9G_2`, tout après le premier `_`) et `signIn` échoue avec
`NotAuthorizedException: Incorrect username or password.` au challenge
`PASSWORD_VERIFIER` — alors que le mot de passe est correct
(`signUp`/`confirmSignUp` passent). Reproduit le 2026-12-17, puis
confirmé : avec un suffixe sans `_` (le `-` seul ne gêne pas), tout le
parcours passe, TOTP inclus.

Contournement du test (signalé dans sa sortie, pas silencieux) : le
provisioning régénère le pool jusqu'à un suffixe sans `_`. Correction
recommandée côté Gognito : générer des suffixes d'ID de pool (et de
client, même alphabet `-`/`_` observé) **alphanumériques**, comme AWS.

## Résultat

✅ Succès complet (SRP + TOTP) le 2026-12-17 contre Gognito 0.5.0,
avec le contournement ci-dessus pour l'écart d'ID de pool.
