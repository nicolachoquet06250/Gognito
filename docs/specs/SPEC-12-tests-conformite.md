# SPEC-12 — Tests de conformité et critères d'acceptation

- **Statut** : Proposition — à valider par Nicolas
- **Phases** : toutes

## 1. Principe

« Mêmes fonctionnalités » se prouve, il ne s'affirme pas. Chaque
opération de la matrice SPEC-11 n'est déclarée couverte que si un test
de conformité passe, et la phase 1 n'est terminée que si un client réel
non modifié fonctionne contre le clone.

## 2. Exigences

- **EX-12-1** — Tests unitaires Go sur le domaine (politique de mot de
  passe, TOTP, codes, challenges, révocation) et tests d'intégration
  HTTP sur le protocole (formes de réponses et d'erreurs, EX-01-3).
- **EX-12-2** — Tests de compatibilité SDK : au minimum AWS SDK Go v2 et
  un client HTTP brut reproduisant les appels d'ArduinoBlock Studio
  (mêmes en-têtes, même parsing d'erreurs `__type`, vérification JWKS
  avec une bibliothèque JWT standard).
- **EX-12-3** — Test d'acceptation phase 1 (EX-00-4) : ArduinoBlock
  Studio SaaS en local, endpoint pointé sur le clone, mode dev factice
  désactivé — inscription, confirmation par code local, connexion,
  enrôlement TOTP, challenge à la connexion suivante, accès dashboard,
  accès admin du compte `super-admin`, refresh, déconnexion globale.
- **EX-12-4** — Chaque erreur de la liste EX-01-3 a un test dédié ;
  chaque écart délibéré par rapport à AWS (SPEC-10) a un test qui le
  documente comme voulu.
- **EX-12-5** — Tests Docker : build de l'image, démarrage avec seed,
  healthcheck, persistance sur volume, mode éphémère, en CI.
- **EX-12-6** — La matrice SPEC-11 et les specs sont mises à jour dans
  le même changement que le code qui modifie la couverture ; une
  opération sans test ne passe pas en « couverte ».
- **EX-12-7** — Horloge injectable dans le domaine pour tester
  expirations (codes, sessions de challenge, jetons, TOTP) sans attendre
  en temps réel.

## 3. Critères de sortie par phase

- **P1** : EX-12-3 vert, matrice P1 complète et testée, image Docker
  utilisable par Nicolas dans son compose.
- **P2** : script AWS CLI de provisioning complet (SPEC-07) vert,
  `USER_SRP_AUTH` compatible avec un client Amplify ou équivalent.
- **P3** : matrice P3 complète ; écarts restants listés et assumés.
- **P4** : à définir si la phase est lancée.
