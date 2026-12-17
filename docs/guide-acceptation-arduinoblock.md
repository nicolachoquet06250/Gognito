# Guide d'acceptation — brancher ArduinoBlock Studio (local) sur Gognito

Objectif : faire tourner le SaaS ArduinoBlock Studio **en local** contre
Gognito au lieu du vrai Amazon Cognito, et dérouler un parcours
d'acceptation complet (inscription → TOTP → dashboard → admin →
refresh → déconnexion globale), en consignant chaque écart.

Ce guide ne modifie pas le dépôt ArduinoBlock Studio : il décrit ce qui
doit y être configurable et les valeurs locales à utiliser. Les noms de
variables ci-dessous sont **génériques** : adapte-les aux noms déjà en
usage dans l'application (préfixe du framework, `.env` généré, etc.) —
ce qui compte est le rôle de chaque variable, pas son nom exact.

> Rappel : Gognito est un clone **de développement local uniquement**.
> Comptes et secrets de ce guide sont des valeurs de test manifestes.
> Ne jamais pointer une production vers Gognito, ne jamais exposer
> Gognito sur Internet.

## 1. Lancer Gognito avec le profil ArduinoBlock

Le seed d'exemple du dépôt (`cognito-seed.exemple.yaml`) contient déjà
le profil complet attendu par le SaaS — rien à créer à la main :

| Élément | Valeur du seed |
|---|---|
| Pool | `eu-west-3_ArduinoBlock` (nom `arduino-block-studio`, région `eu-west-3`, MFA `OPTIONAL`, politique mot de passe 8+ maj/min/chiffre, attribut requis `email`) |
| Client | `gognito-arduino-block-web` (nom `web`), **avec secret** (valeur dans le fichier seed), flux `USER_PASSWORD`, `REFRESH_TOKEN`, `ADMIN_USER_PASSWORD`, `USER_SRP`, `USER_AUTH`, `CUSTOM_AUTH` |
| Groupes | `super-admin` (précédence 1), `support` (10), `finance` (20) |
| Owner | `nicolas@exemple.fr` / `Owner!2026`, groupe `super-admin`, confirmé, **TOTP pré-enrôlé** (secret dans le seed, aussi dans le README) |
| Cliente | `marie@exemple.fr` / `Maker!2026`, confirmée, sans groupe, sans TOTP |
| Support | `support@exemple.fr`, groupe `support` (mot de passe dans le seed) |
| Finance | `finance@exemple.fr`, groupe `finance` (mot de passe dans le seed) |
| URLs OAuth | callback `http://localhost:3000/callback`, logout `http://localhost:3000/` |
| Extras phase 4 | Hosted UI, IdP simulé `GoogleSimule`, identity pool `arduino-block-identity` (ignorables pour ce parcours) |

Points d'attention avant de commencer :

- **Port de l'application** : si le SaaS local n'écoute pas sur
  `localhost:3000`, copie le seed en `cognito-seed.local.yaml`, ajuste
  `callbackUrls`/`logoutUrls`, et lance Gognito sur cette copie. Ne
  modifie pas le seed d'exemple versionné pour un besoin local.
- **MFA du pool `OPTIONAL`** : l'owner a un TOTP pré-enrôlé, les autres
  comptes non. C'est ce qui permet de tester à la fois le challenge
  TOTP (owner) et l'enrôlement TOTP (marie, §4 étape 6). Si
  l'application exige le TOTP pour les super-admins, c'est son contrôle
  à elle qui doit refuser un super-admin sans TOTP — à vérifier dans le
  parcours, pas un réglage du seed.
- **Id du pool** : le pool local (`eu-west-3_ArduinoBlock`) diffère
  forcément du pool de production. L'application doit donc lire l'id du
  pool depuis sa configuration locale (§2), pas le déduire ni le coder
  en dur. Ne cherche pas à faire coïncider les deux ids.

### Option A — binaire local (recommandé pour l'acceptation)

```bash
bash scripts/build.sh
COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml \
COGNITO_LOCAL_DB=gognito-acceptation.db \
COGNITO_LOCAL_DEV_CODES=on \
./bin/gognito
# API : http://localhost:9229 — IHM : http://localhost:9229/ui/
# Santé : curl http://localhost:9229/healthz
```

`COGNITO_LOCAL_DB` sur fichier (pas `:memory:`) pour que les comptes
créés pendant le parcours survivent à un redémarrage de Gognito.
`COGNITO_LOCAL_DEV_CODES=on` active `GET /_dev/codes` (récupération
automatique des codes) ; sans lui, les codes restent lisibles dans
l'IHM « Codes locaux » et dans les logs. Pour repartir de zéro :
arrêter Gognito et supprimer `gognito-acceptation.db` (et son `.key`),
ou activer `COGNITO_LOCAL_DEV_RESET=on` et appeler `POST /_dev/reset`.

### Option B — Docker

```bash
docker compose -f compose.exemple.yml up --build
# API : http://localhost:9229 — IHM : http://localhost:9229/ui/
# Mailpit (codes par email local) : http://localhost:8025
```

Le compose monte déjà le seed d'exemple en lecture seule et persiste la
base dans le volume `gognito-data`. Voir
[guide-docker.md](guide-docker.md) pour les tests d'image et le
multi-arch.

## 2. Configuration côté application

Valeurs locales à fournir à l'application (noms génériques, à adapter) :

| Rôle | Valeur locale | Remarque |
|---|---|---|
| Endpoint Cognito (API `cognito-idp`) | `http://localhost:9229` | Seul changement si l'app passe déjà par un endpoint configurable du SDK AWS |
| Id du pool | `eu-west-3_ArduinoBlock` | Celui du seed, pas celui de production |
| Id du client | `gognito-arduino-block-web` | |
| Secret du client | valeur `secret:` du seed | Sert au `SecretHash` ; valeur de test, pas un vrai secret |
| Région | `eu-west-3` | Cohérente avec le préfixe du pool ; aucun appel AWS réel n'en dépend |
| Émetteur JWT attendu (`iss`) | `http://localhost:9229/eu-west-3_ArduinoBlock` | Voir ci-dessous |
| URL JWKS | `http://localhost:9229/eu-west-3_ArduinoBlock/.well-known/jwks.json` | Voir ci-dessous |
| Identifiants AWS (appels admin signés) | factices, ex. `local` / `local` | Gognito accepte la signature SigV4 sans la vérifier (local uniquement, ADR-0009) |

Ce qui doit changer côté application, **si ce n'est pas déjà le cas**
(à vérifier dans son code, ce guide ne le présume pas) :

1. **Endpoint configurable** : le client Cognito (SDK AWS ou appels
   HTTP directs) doit accepter un endpoint autre que celui d'AWS,
   piloté par la configuration d'environnement, avec le comportement
   production inchangé par défaut.
2. **Émetteur et JWKS configurables** : si l'application construit
   l'`iss` attendu au format AWS
   (`https://cognito-idp.<région>.amazonaws.com/<poolId>`) et/ou l'URL
   JWKS à partir de la région et du pool, il faut pouvoir les surcharger
   en local — Gognito émet `iss = <endpoint>/<poolId>` et sert le JWKS
   sous `<endpoint>/<poolId>/.well-known/jwks.json`. La surcharge doit
   être **locale uniquement** : en production, la vérification reste
   strictement celle d'AWS (signature, `iss`, `aud` = id du client,
   `token_use`, expiration).
3. **Cohérence de l'endpoint vu des deux côtés** : l'`iss` contient
   l'endpoint tel que Gognito le connaît
   (`COGNITO_LOCAL_ENDPOINT`, défaut `http://localhost:9229`). Si
   l'application tourne dans un conteneur et joint Gognito via un autre
   nom d'hôte, lancer Gognito avec `COGNITO_LOCAL_ENDPOINT` égal à
   l'URL que l'application utilise pour vérifier les jetons, sinon
   l'`iss` ne correspondra pas.
4. **Mode dev factice désactivable** : si l'application a un mode de
   développement qui contourne Cognito (utilisateur simulé, jetons
   factices), il doit pouvoir être **complètement désactivé** pour ce
   parcours, de façon vérifiable (étape 12) — sinon l'acceptation ne
   prouve rien.
5. Rien d'autre ne devrait changer : `SecretHash`, challenges
   (`SOFTWARE_TOKEN_MFA`, `MFA_SETUP`), refresh, `GlobalSignOut`,
   claim `cognito:groups` suivent le protocole Cognito (voir la matrice
   [SPEC-11](specs/SPEC-11-couverture-api-phases.md)). Tout écart
   constaté se consigne dans la grille du §5 plutôt que de se contourner
   en silence côté application.

## 3. Préparation

1. Gognito lancé (§1), `curl http://localhost:9229/healthz` répond
   `{"status":"ok",...}`.
2. Application lancée en local avec la configuration du §2, mode dev
   factice désactivé.
3. IHM Gognito ouverte sur `http://localhost:9229/ui/` (écran « Codes
   locaux » à portée de main) ; si `COGNITO_LOCAL_DEV_CODES=on`, les
   codes sont aussi récupérables par
   `curl "http://localhost:9229/_dev/codes?username=<email>"`.
4. Un générateur de codes TOTP pour l'owner : application
   d'authentification avec le secret TOTP du seed, ou
   `oathtool --totp -b <secret-du-seed>` si installé.

## 4. Parcours d'acceptation

Chaque étape indique le résultat attendu. Tout écart va dans la grille
du §5, avec le côté responsable présumé (Gognito ou application).

1. **Inscription** — créer un compte neuf depuis l'application (email
   jamais utilisé, mot de passe conforme à la politique du pool).
   Attendu : compte créé non confirmé, code de confirmation livré
   (IHM « Codes locaux », logs Gognito, Mailpit si compose, ou
   `/_dev/codes`).
2. **Confirmation** — saisir le code dans l'application.
   Attendu : compte confirmé ; un code faux est refusé proprement.
3. **Première connexion (compte neuf)** — se connecter avec le compte
   de l'étape 1. Attendu : session ouverte, dashboard client affiché,
   aucun accès admin (pas de groupe).
4. **Connexion cliente seedée** — se déconnecter, se connecter en
   `marie@exemple.fr`. Attendu : dashboard client, plan gratuit/découverte
   selon les règles de l'application.
5. **Vérification des jetons** — si l'application expose un moyen de
   contrôle (logs, page de debug, décodage manuel du JWT) : `iss` =
   `http://localhost:9229/eu-west-3_ArduinoBlock`, `aud` =
   `gognito-arduino-block-web`, signature vérifiée via le JWKS local.
   Attendu : aucune erreur de vérification, aucun appel vers AWS.
6. **Enrôlement TOTP** — avec marie (ou le compte neuf), activer le
   TOTP depuis l'application si elle le propose
   (`AssociateSoftwareToken` + `VerifySoftwareToken` +
   `SetUserMFAPreference`). Attendu : secret présenté (QR ou clé),
   code accepté, TOTP marqué actif. Si l'application ne propose pas
   l'enrôlement, consigner l'écart comme « non couvert côté app » et
   continuer avec l'owner pré-enrôlé.
7. **Challenge TOTP** — se déconnecter, se reconnecter avec le compte
   enrôlé à l'étape 6 (ou l'owner). Attendu : challenge
   `SOFTWARE_TOKEN_MFA` présenté après le mot de passe, code TOTP
   accepté, code faux ou rejoué refusé.
8. **Dashboard client** — parcourir les écrans client connectés
   (projets, abonnement) avec marie. Attendu : données du compte,
   aucune erreur d'authentification dans les logs des deux côtés.
9. **Admin super-admin** — se connecter en `nicolas@exemple.fr`
   (mot de passe + challenge TOTP), ouvrir l'administration.
   Attendu : accès admin complet (claim `cognito:groups` contient
   `super-admin`), plan interne le cas échéant.
10. **Cloisonnement des rôles** — se connecter en `support@exemple.fr`
    puis `finance@exemple.fr`. Attendu : accès limités à leur rôle,
    administration complète refusée si l'application la réserve aux
    `super-admin`.
11. **Refresh** — rester connecté au-delà de l'expiration de l'access
    token (ou forcer un refresh selon les moyens de l'application :
    rechargement, appel API après expiration). Attendu : renouvellement
    transparent via le refresh token, sans ressaisie du mot de passe.
    Note : le `SecretHash` du refresh est accepté calculé sur le
    `username` ou sur le `sub` (les deux usages existent).
12. **Mode dev factice désactivé** — vérifier qu'aucun contournement
    n'est actif : un mot de passe faux est refusé, un compte inexistant
    est refusé, et couper Gognito fait échouer la connexion (preuve que
    l'application parle bien à Gognito). Relancer Gognito ensuite : les
    comptes créés sont toujours là (base fichier ou volume).
13. **Déconnexion globale** — depuis l'application (ou l'IHM Gognito),
    déclencher `GlobalSignOut` pour marie, puis tenter un refresh avec
    son refresh token. Attendu : refresh refusé (révoqué). Limite
    connue, identique au vrai Cognito : un access/ID token déjà émis
    reste valide jusqu'à son expiration — ne pas consigner cela comme
    un écart.
14. **Mot de passe oublié** (optionnel mais recommandé) — demander une
    réinitialisation pour le compte neuf, récupérer le code localement,
    définir un nouveau mot de passe, se reconnecter. Attendu : parcours
    complet sans email réel.

## 5. Grille de consignation des écarts

À remplir pendant le parcours (copier le tableau dans le compte rendu
d'acceptation). Un écart n'est clos que lorsqu'il est corrigé **et**
revérifié en rejouant l'étape.

| # | Étape | Attendu | Observé | Gravité (bloquant / majeur / mineur) | Côté (Gognito / app / config) | Suite (correction, contournement assumé, non-objectif) |
|---|---|---|---|---|---|---|
| 1 | | | | | | |
| 2 | | | | | | |
| 3 | | | | | | |

Verdict d'acceptation à consigner en fin de parcours : date, version de
Gognito (`VERSION` / `/healthz`), mode de lancement (binaire ou Docker),
étapes réussies / échouées / non couvertes, écarts ouverts et leur
gravité. Tant qu'un écart bloquant reste ouvert, le branchement local
n'est pas considéré comme accepté.
