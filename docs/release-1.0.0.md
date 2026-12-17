# Gognito 1.0.0 — notes de release (prêtes à coller)

> À coller dans la release GitHub `v1.0.0` par Nicolas, après copie
> de `ci/release.yml` dans `.github/workflows/` et pose du tag.
> Rien n'est publié automatiquement par les scripts locaux.

---

**Gognito** est un clone d'Amazon Cognito codé en Go, pour le
**développement local uniquement**, dockerisable, avec une IHM web
Vue 3 intégrée au binaire final. Changez uniquement l'endpoint dans
votre application ; le code Cognito reste le même.

## Démarrage en 1 minute

Binaire (archive de votre plateforme ci-dessous) :

```bash
tar xzf gognito_1.0.0_linux_amd64.tar.gz
cd gognito_1.0.0_linux_amd64
COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml ./gognito
# API Cognito : http://localhost:9229 — IHM : http://localhost:9229/ui/
```

Docker :

```bash
docker run --rm -p 9229:9229 ghcr.io/nicolachoquet06250/gognito:1.0.0
```

Comptes du seed d'exemple (test uniquement) :
`nicolas@exemple.fr` / `Owner!2026` (super-admin, TOTP pré-enrôlé),
`marie@exemple.fr` / `Maker!2026`.

## Ce qui est dedans

- User Pools complet : inscription/confirmation, connexion mot de
  passe et **SRP**, JWT RS256 + JWKS local, `cognito:groups`, TOTP
  réel, SMS MFA simulé, appareils de confiance, rotation du refresh.
- Administration : CRUD pools/clients/groupes/utilisateurs,
  `ListUsers` filtres/pagination, `AdminInitiateAuth`,
  `NEW_PASSWORD_REQUIRED`, import CSV, tags.
- Hosted UI locale + OAuth2/OIDC (code + PKCE, client_credentials,
  userInfo, logout), fédération simulée, triggers en webhooks
  locaux, identity pools simulés, passwordless OTP et **WebAuthn
  réel**.
- IHM Vue 3 embarquée : CRUD complet, codes locaux, testeur de
  connexion avec jetons décodés, recherche Ctrl+K, FR/EN.
- Conformité prouvée contre **jose, openid-client, SDK AWS Go v2 et
  aws-amplify** (SRP + MFA) ; fuzz du protocole sans panic.

## Artefacts

Archives `linux/amd64`, `linux/arm64`, `darwin/amd64`,
`darwin/arm64` (tar.gz), `windows/amd64` (zip), chacune avec README,
LICENSE, CHANGELOG et seed d'exemple ; `checksums.txt` (SHA256) et
`sbom.json` (modules Go, CycloneDX). Image Docker multi-arch sur
GHCR. Vérification : `sha256sum -c checksums.txt`.

## Limites connues

Local uniquement, jamais en production. SigV4 admin non vérifié,
fédération/SMS simulés, credentials Identity Pools factices, import
CSV sans S3 réel. Détail dans le CHANGELOG et `SECURITY.md`.

Licence MIT.
