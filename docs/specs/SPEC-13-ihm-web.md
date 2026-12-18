# SPEC-13 — IHM web intégrée au binaire

- **Statut** : Phase 1 : socle branché sur données réelles, consultation + testeur
  IHM web codée en **Vue 3**, **intégrée au binaire final**, moderne et
  épurée mais complète et humainement compréhensible.
  Le détail ci-dessous est proposé, à valider.
- **Phases** : socle en phase 1, complète en phase 2 (alignée sur
  l'API Admin, SPEC-07)

## 1. Intention

La console AWS Cognito est puissante mais cryptique. L'IHM du clone doit
permettre de tout voir et tout faire **sans connaître le vocabulaire
AWS** : libellés humains d'abord (« Groupes d'utilisateurs »), terme
technique en sous-titre (`User pool`), explications courtes là où un
concept peut bloquer (SecretHash, challenge MFA, JWKS…), états vides qui
guident au lieu d'afficher un tableau vide.

## 2. Carte de l'IHM

```mermaid
flowchart TB
    UI["IHM /ui/ — Vue 3 embarquée dans le binaire"]
    UI --> DASH["Vue d'ensemble<br/>état, endpoint, pools, compteurs,<br/>config .env à copier"]
    UI --> POOLS["Groupes d'utilisateurs (User pools)<br/>créer, configurer mot de passe et MFA"]
    POOLS --> CLIENTS["Applications (App clients)<br/>secret affiché une fois, flux autorisés"]
    POOLS --> USERS["Utilisateurs<br/>recherche, fiche, attributs, groupes,<br/>activer/désactiver, réinitialiser, supprimer"]
    POOLS --> GROUPS["Groupes<br/>membres, précédence"]
    UI --> CODES["Codes et messages locaux<br/>confirmation, reset, SMS simulé"]
    UI --> TEST["Testeur de connexion<br/>simuler un login, voir le challenge,<br/>décoder les jetons JWT, lien JWKS"]
    UI --> SEED["Seed<br/>voir l'état appliqué, exporter l'existant en YAML"]
    UI --> SETTINGS["Réglages locaux<br/>livraison des codes, endpoints dev,<br/>réinitialiser les données"]
```

## 3. Exigences fonctionnelles

- **EX-13-1** — Servie par le binaire Go lui-même sur `/ui/` (assets
  embarqués, ADR-0013) : aucun serveur web séparé, aucun Node à
  l'exécution, fonctionne dans le conteneur Docker comme hors Docker.
- **EX-13-2** — Vue d'ensemble : état du service, endpoint à configurer
  dans l'application cliente (avec boutons « copier » pour les variables
  d'environnement), nombre de pools/utilisateurs/groupes, derniers codes
  émis, avertissement « développement local uniquement » toujours
  visible mais discret.
- **EX-13-3** — Pools : liste, création, fiche avec politique de mot de
  passe et configuration MFA expliquées en langage humain, suppression
  avec confirmation explicite (nom à retaper).
- **EX-13-4** — Applications (clients) : création avec ou sans secret,
  secret affiché **une seule fois** avec bouton copier, flux
  d'authentification autorisés en cases à cocher libellées humainement
  (« Connexion par mot de passe », « Rafraîchissement de session »…),
  durées de validité des jetons.
- **EX-13-5** — Utilisateurs : recherche et filtres (statut, groupe),
  création (mot de passe temporaire ou permanent), fiche complète
  (attributs éditables, groupes, statut, MFA), actions : confirmer,
  activer/désactiver, réinitialiser le mot de passe, déconnecter partout
  (`GlobalSignOut`), supprimer — chaque action destructive confirmée et
  expliquée.
- **EX-13-6** — Groupes : création, description, précédence, gestion des
  membres depuis le groupe ou depuis la fiche utilisateur.
- **EX-13-7** — Codes et messages locaux : boîte de réception des codes
  de confirmation/réinitialisation/SMS simulés (utilisateur, type,
  code, expiration), pour ne pas avoir à fouiller les logs ; c'est la
  surface humaine de l'ADR-0007.
- **EX-13-8** — Testeur de connexion : choisir un pool, un client, saisir
  identifiant/mot de passe, voir la réponse réelle (jetons décodés avec
  leurs claims expliqués, ou challenge MFA à compléter), lien vers le
  JWKS du pool. Pédagogique autant que pratique.
- **EX-13-9** — Seed : voir ce que le seed a appliqué au démarrage,
  exporter l'état courant en YAML réutilisable comme seed.
- **EX-13-10** — Réglages locaux : mode de livraison des codes, état des
  endpoints `/_dev/*`, réinitialisation complète des données
  (confirmation forte), informations de version.
- **EX-13-11** — Aucun secret n'est réaffiché après création (secret
  client, secret TOTP, mots de passe) ; les jetons ne sont montrés que
  dans le testeur, à la demande explicite.
- **EX-13-13** — Enrôlement TOTP dans le testeur (2026-12-18) :
  annuaire MFA obligatoire et compte non enrôlé (`MFA_SETUP`) → écran
  d'enrôlement avec QR code otpauth généré localement, secret copiable
  (affiché une seule fois, à la demande explicite, exception bornée à
  EX-13-11 comme les jetons du testeur), validation du premier code
  puis jetons ; code faux réessayable sans perdre le secret. En MFA
  optionnel, activation volontaire après connexion (access token).
- **EX-13-12** — L'IHM consomme une API interne `/_ui/api/*` servie par
  le même binaire, adossée aux mêmes services du domaine que le
  protocole AWS (ADR-0011) : impossible de diverger.

## 4. Exigences d'expérience

- **EX-13-13** — Moderne et épurée : mise en page claire, sidebar de
  navigation, thèmes clair / sombre / système, responsive (utilisable
  sur mobile pour consulter un code), accessible au clavier, contrastes
  corrects.
- **EX-13-14** — Humainement compréhensible : français par défaut
  (anglais en option ultérieure), libellés humains + terme AWS en
  sous-titre, aide contextuelle courte, messages d'erreur traduits en
  phrases actionnables (le `__type` AWS reste visible en détail).
- **EX-13-15** — Retours immédiats : confirmations d'action, erreurs
  près du champ concerné, états de chargement, aucun rechargement de
  page complet (SPA).
- **EX-13-16** — Sécurité locale : l'IHM est une surface
  d'administration ; même frontière de confiance que l'API Admin
  (ADR-0009), jeton d'accès optionnel par variable d'environnement,
  désactivable entièrement (`COGNITO_LOCAL_UI=off`) pour les CI.

## 5. Phasage proposé

- **Phase 1 (socle)** : vue d'ensemble, pools/clients/groupes en
  lecture, utilisateurs en lecture + actions simples, codes locaux,
  testeur de connexion. De quoi piloter le MVP sans logs.
- **Phase 2 (complète)** : CRUD complet aligné sur SPEC-07, seed
  exportable, réglages.

## 6. Critères d'acceptation

- Ouvrir `http://localhost:9229/ui/` après `docker compose up` : le pool
  seedé, ses groupes et ses utilisateurs sont visibles et compréhensibles
  sans documentation.
- Récupérer un code de confirmation dans l'IHM et terminer une
  inscription de bout en bout.
- Tester une connexion avec TOTP dans le testeur et lire les claims du
  jeton, dont `cognito:groups`.
