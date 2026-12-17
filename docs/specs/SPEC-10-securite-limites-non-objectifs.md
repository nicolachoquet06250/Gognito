# SPEC-10 — Sécurité locale, limites, non-objectifs

- **Statut** : Proposition — à valider par Nicolas
- **Phases** : toutes

## 1. Posture

Le clone manipule de vrais mécanismes d'authentification (mots de passe,
TOTP, JWT) mais pour des **comptes de test locaux**. La sécurité visée
est : ne pas fuiter les secrets de test, ne pas créer de fausse
confiance, et ne jamais pouvoir être confondu avec un service de
production.

## 2. Exigences

- **EX-10-1** — Avertissement au démarrage et dans la documentation :
  « développement local uniquement, ne pas exposer, ne pas utiliser en
  production ». Écoute `127.0.0.1` par défaut hors Docker.
- **EX-10-2** — Mots de passe hachés Argon2id, secrets TOTP chiffrés au
  repos, refresh tokens hachés, secrets clients hachés (ADR-0012) —
  même en local, parce que les habitudes et le code doivent être les
  bons.
- **EX-10-3** — Endpoints `/_dev/*` désactivés par défaut ; quand ils
  sont activés, un log d'avertissement le rappelle à chaque démarrage.
- **EX-10-4** — Limitations de débit locales configurables (connexions,
  renvois de codes) pour reproduire `TooManyRequestsException` /
  `LimitExceededException` ; désactivables pour les tests de charge
  locaux.
- **EX-10-5** — Aucun appel réseau sortant par défaut ; SMTP Mailpit
  uniquement si configuré. Aucune télémétrie.
- **EX-10-6** — Les clés de signature JWT sont générées localement et
  persistées avec la base ; leur perte invalide les jetons émis, ce qui
  est acceptable et documenté en local.

## 3. Non-objectifs explicites

- Production, exposition Internet, haute disponibilité, sauvegardes.
- Conformité (RGPD, SOC…), audit, advanced security AWS, WAF.
- Envoi réel d'emails/SMS, domaines personnalisés, certificats publics.
- Compatibilité avec les quotas, la facturation et les limites AWS.
- Identity Pools et fédération réelle avant la phase 4 (ADR-0010), et
  alors uniquement sous forme simulée locale.

## 4. Limites assumées (à documenter dans le README du produit)

- Les JWT émis restent valides jusqu'à expiration même après
  `GlobalSignOut` (comme le vrai Cognito, EX-04-11).
- La signature SigV4 des appels admin n'est pas vérifiée par défaut
  (ADR-0009) : quiconque atteint le port peut administrer les pools
  locaux. D'où EX-10-1.
- Les messages d'erreur reproduisent les `__type` AWS ; le texte exact
  des `message` peut différer dans les cas non figés par test.
