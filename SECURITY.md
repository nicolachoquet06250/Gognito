# Sécurité

## Périmètre

Gognito est un clone d'Amazon Cognito pour le **développement local
uniquement**. Il n'est pas conçu, audité ni durci pour un usage en
production ou une exposition réseau :

- la signature SigV4 des appels d'administration est acceptée sans
  vérification (ADR-0009) ;
- les codes de confirmation/reset sont lisibles dans les logs et
  l'IHM locale, et via `/_dev/codes` si activé explicitement
  (désactivé par défaut, comme `/_dev/reset`) ;
- la fédération, le SMS et les credentials Identity Pools sont
  simulés localement ;
- n'utilisez que des comptes et secrets de test.

Défauts sûrs pour un poste de développement : écoute sur
`127.0.0.1:9229`, endpoints dev désactivés, limite de débit active,
logs JSON sans secret ni jeton, secrets chiffrés au repos
(AES-256-GCM, clé `0600`), en-têtes de sécurité sur les réponses.
L'API interne de l'IHM peut être protégée par
`COGNITO_LOCAL_UI_TOKEN`, ou l'IHM désactivée par
`COGNITO_LOCAL_UI=off`.

## Signaler un problème

Ouvrez une issue GitHub sur le dépôt
(`nicolachoquet06250/Gognito`) en décrivant le scénario local
concerné. S'agissant d'un outil de développement local, il n'y a pas
de processus de divulgation coordonnée ni de SLA ; les correctifs
passent par le workflow habituel (branche, PR, review).
