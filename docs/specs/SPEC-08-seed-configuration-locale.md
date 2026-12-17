# SPEC-08 — Seed déclaratif et configuration locale

- **Statut** : Proposition — à valider par Nicolas
- **Phase** : 1

## 1. Objectif

Démarrer le clone déjà provisionné (pool, client, groupes, utilisateurs
de test) depuis un fichier versionné avec le projet client, pour que
`docker compose up` suffise. C'est ce qui remplace le mode dev factice
d'ArduinoBlock Studio (comptes de démonstration codés en dur).

## 2. Exemple de seed (format proposé, ADR-0006)

```yaml
# cognito-seed.yaml — développement local uniquement
pools:
  - name: arduino-block-studio
    region: eu-west-3
    passwordPolicy: { minimumLength: 8, requireUppercase: true,
                      requireLowercase: true, requireNumbers: true }
    mfa: OPTIONAL
    clients:
      - name: web
        generateSecret: true
        explicitAuthFlows: [ALLOW_USER_PASSWORD_AUTH, ALLOW_REFRESH_TOKEN_AUTH]
    groups: [super-admin, support, finance]
    users:
      - email: nicolas@exemple.fr
        password: "Owner!2026"   # mot de passe de TEST, jamais un vrai secret
        name: Nicolas Choquet
        groups: [super-admin]
        confirmed: true
        totp: true               # secret TOTP généré et affiché une fois au boot
      - email: marie@exemple.fr
        password: "Maker!2026"
        name: Marie Dupont
        confirmed: true
```

## 3. Exigences

- **EX-08-1** — Seed chargé au démarrage si le fichier est fourni
  (variable d'environnement ou flag) ; idempotent : redémarrer avec le
  même seed ne duplique rien et ne réinitialise pas les mots de passe
  modifiés, sauf option explicite `reset: true`.
- **EX-08-2** — Identifiants stables : pool et client peuvent imposer
  leurs IDs dans le seed, pour que le `.env` de l'application cliente ne
  change jamais entre deux démarrages.
- **EX-08-3** — Utilisateurs seedés : confirmés ou non, groupes,
  attributs, TOTP pré-enrôlé optionnel (secret affiché une fois dans les
  logs ou fourni dans le seed pour les tests déterministes).
- **EX-08-4** — Livraison locale des codes (confirmation, reset, SMS
  simulé) : toujours dans les logs structurés ; en option SMTP vers
  Mailpit ; en option endpoint dev `GET /_dev/codes?username=…`
  **désactivé par défaut** (ADR-0007).
- **EX-08-5** — Reset complet pour les tests : endpoint dev
  `POST /_dev/reset` (désactivé par défaut) ou redémarrage avec base
  éphémère (SPEC-09) ; après reset, le seed est réappliqué.
- **EX-08-6** — Configuration par variables d'environnement préfixées
  `COGNITO_LOCAL_` (port, adresse d'écoute, fichier de base, seed,
  livraison des codes, niveau de log) ; valeurs par défaut sûres pour le
  local (écoute `127.0.0.1` hors Docker, `0.0.0.0` dans le conteneur).
- **EX-08-7** — Aucun secret réel dans les exemples : les mots de passe
  d'exemple sont manifestement des mots de passe de test, et la
  documentation avertit de ne jamais y mettre de vrais identifiants.

## 4. Critères d'acceptation

- `docker compose up` avec le seed d'exemple : connexion immédiate du
  compte `nicolas@exemple.fr`, challenge TOTP, groupe `super-admin` dans
  le jeton.
- Deux démarrages successifs donnent les mêmes IDs de pool et de client.
