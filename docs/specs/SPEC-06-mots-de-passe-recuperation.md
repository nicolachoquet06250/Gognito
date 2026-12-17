# SPEC-06 — Mots de passe : politique, changement, récupération

- **Statut** : Phase 1 implémentée (temporaire admin en phase 2)
- **Phase** : 1

## 1. Exigences

- **EX-06-1** — Politique par pool (SPEC-02) appliquée partout où un mot
  de passe est défini : `SignUp`, `ConfirmForgotPassword`,
  `ChangePassword`, `AdminSetUserPassword`, `NEW_PASSWORD_REQUIRED`.
  Violation → `InvalidPasswordException` avec un message exploitable.
- **EX-06-2** — Stockage : hachage Argon2id salé (ADR-0012) ; aucun mot
  de passe en clair, ni en base, ni dans les logs, ni dans le seed
  persisté (le seed contient des mots de passe de test en clair dans le
  fichier de l'utilisateur : avertissement documenté, SPEC-08).
- **EX-06-3** — `ForgotPassword` génère un code de réinitialisation
  (6 chiffres, validité configurable, défaut 1 h), livré localement
  (SPEC-08), réponse `CodeDeliveryDetails` comme le vrai service ;
  utilisateur inconnu → comportement figé par test (le vrai Cognito
  répond `UserNotFoundException` selon la configuration de prévention
  d'énumération du pool ; les deux modes sont supportés).
- **EX-06-4** — `ConfirmForgotPassword` : code + nouveau mot de passe ;
  succès → ancien mot de passe invalide, refresh tokens révoqués
  (comportement documenté), statut utilisateur restauré si
  `RESET_REQUIRED`.
- **EX-06-5** — `ChangePassword` (jeton d'accès) : ancien mot de passe
  vérifié (`NotAuthorizedException` si faux), nouveau mot de passe
  soumis à la politique.
- **EX-06-6** — Mot de passe temporaire admin (SPEC-07) : statut
  `FORCE_CHANGE_PASSWORD`, challenge `NEW_PASSWORD_REQUIRED` à la
  connexion, expiration configurable.
- **EX-06-7** — Phase 2 : `AdminResetUserPassword` (statut
  `RESET_REQUIRED`, code de réinitialisation), `AdminSetUserPassword`
  (permanent ou temporaire).

## 2. Critères d'acceptation

- Mot de passe oublié de bout en bout en local : demande, code lu dans
  les logs/Mailpit, réinitialisation, connexion avec le nouveau mot de
  passe, échec avec l'ancien.
- Un mot de passe trop faible est refusé aux quatre points d'entrée avec
  `InvalidPasswordException`.
