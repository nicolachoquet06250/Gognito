# SPEC-00 — Vue d'ensemble et périmètre

- **Statut** : Proposition — à valider par Nicolas
- **Date** : 2026-12-17

## 1. Intention (décidée par Nicolas)

Un clone d'Amazon Cognito, codé en **Go**, offrant **les mêmes
fonctionnalités**, destiné **au développement local uniquement**, et
**dockerisable**.

## 2. Problème résolu

Tester une application qui dépend de Cognito impose aujourd'hui soit de
parler au vrai service AWS (compte, réseau, codes envoyés par email,
données de test dans un pool réel), soit de tricher avec un mode dev
factice (faux jetons, codes fixes) qui ne prouve rien sur le parcours
réel : signature JWT, JWKS, challenges MFA, erreurs exactes, groupes.

Cas d'usage : **n'importe quelle application cliente de Cognito** —
SDK AWS, Amplify, ou client HTTP maison — doit fonctionner en local
contre le clone **sans mode dev factice et sans modifier son code**,
uniquement en changeant l'endpoint. Gognito est un utilitaire
autonome : il reproduit les fonctionnalités d'Amazon Cognito, sans
lien avec une application particulière.

## 3. Utilisateurs cibles

- Le développeur d'une application cliente de Cognito (Nicolas d'abord).
- Ses tests automatisés (unitaires, e2e) qui ont besoin d'un Cognito
  déterministe, réinitialisable, sans réseau.
- Éventuellement d'autres développeurs, si le projet devient public
  (question ouverte, voir README).

## 4. Périmètre

### 4.1 Dans le périmètre

- **Cognito User Pools** : pools, clients d'application, utilisateurs,
  groupes, attributs, authentification, MFA TOTP, jetons JWT, JWKS.
- **Compatibilité filaire** : protocole AWS JSON 1.1, en-tête
  `X-Amz-Target`, formes de réponses et d'erreurs identiques
  (SPEC-01).
- **Provisioning local** : API d'administration et seed déclaratif
  (SPEC-07, SPEC-08).
- **Docker** : image unique, compose d'exemple, volume de données
  optionnel (SPEC-09).
- **IHM web Vue 3 intégrée au binaire** : moderne, épurée, complète,
  humainement compréhensible (SPEC-13, décidé par Nicolas).

### 4.2 Hors périmètre initial (phases ultérieures, SPEC-11)

- Identity Pools (`GetId`, `GetCredentialsForIdentity`, …) : autre API,
  autre modèle ; phase 4 au plus tôt (ADR-0010).
- Hosted UI / managed login et OAuth2/OIDC hébergés ; fédération
  d'identité réelle (Google, Apple, SAML…) ; phase 4, sous forme simulée.
- Lambda triggers réels ; remplacés plus tard par des webhooks locaux.
- Advanced security, détection de risque, WAF, quotas AWS, facturation,
  réplication multi-région, domaines personnalisés réels : jamais
  (SPEC-10).

## 5. État de l'art (vérifié le 2026-12-17)

- **cognito-local** (JavaScript) : émulateur partiel assumé (« good
  enough »), MFA limité au SMS, pas de TOTP, flux limité à
  `USER_PASSWORD_AUTH`, port 9229, codes de confirmation dans la console.
  Source : <https://npm.io/package/cognito-local>
- **kumolo** : émulateur multi-services dont Cognito User Pools, support
  partiel de nombreuses opérations, JWKS local, port 5566.
  Source : <https://optiflowic.github.io/kumolo-docs/services/cognito/>
- Référence d'autorisation AWS (opérations signées IAM vs opérations
  publiques à jeton/session) :
  <https://docs.aws.amazon.com/cognito/latest/developerguide/security_iam_service-with-iam.html>

Différenciation visée : **fidélité d'abord** (TOTP réel, erreurs exactes,
révocation réelle, groupes dans les jetons), **seed déclaratif** pour
docker compose, **binaire Go unique** sans runtime, et conformité prouvée
par des tests contre des clients réels (SDK AWS, Amplify, jose,
openid-client).

## 6. Exigences

- **EX-00-1** — Le service ne doit jamais être présenté ni utilisable
  comme un service d'authentification de production (SPEC-10).
- **EX-00-2** — Toute fonctionnalité Cognito absente doit répondre par
  une erreur explicite et documentée dans la matrice SPEC-11, jamais par
  un succès silencieux ou une réponse inventée.
- **EX-00-3** — Le comportement de référence est celui du vrai Cognito ;
  tout écart délibéré (codes dans les logs, seed, reset) est confiné à
  des surfaces locales documentées et désactivables.
- **EX-00-4** — La phase 1 est terminée quand le parcours inscription
  → confirmation → connexion → TOTP → jetons vérifiés via JWKS passe
  contre le clone en local, prouvé par les tests de conformité.
