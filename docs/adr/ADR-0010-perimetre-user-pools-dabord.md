# ADR-0010 — User Pools d'abord ; Identity Pools et Hosted UI en phase 4

- **Statut** : Décidé (Nicolas, 2026-12-17)
- **Date** : 2026-12-17

## Contexte

« Cognito » recouvre plusieurs produits : **User Pools** (annuaire,
authentification, JWT), **Identity Pools** (credentials AWS temporaires
pour des identités fédérées), **Hosted UI / managed login** (pages
hébergées OAuth2/OIDC), fédération d'identité, Lambda triggers.
« Mêmes fonctionnalités » est l'objectif, mais tout livrer d'un coup
retarderait le premier usage réel (ArduinoBlock Studio n'utilise que
User Pools).

## Décision

- Phases 1 à 3 : **User Pools uniquement**, jusqu'à couverture complète
  de la matrice SPEC-11.
- Phase 4, si lancée : Hosted UI/OIDC local, fédération simulée,
  triggers en webhooks locaux, Identity Pools simulés — chacun avec sa
  propre spec avant implémentation.
- Les opérations hors périmètre répondent une erreur explicite
  (EX-00-2), jamais un faux succès.

```mermaid
flowchart LR
    P1["Phase 1<br/>MVP drop-in User Pools<br/>+ IHM socle"] --> P2["Phase 2<br/>Admin complet, SRP<br/>+ IHM complète"]
    P2 --> P3["Phase 3<br/>Fidélité étendue<br/>attributs, appareils, import"]
    P3 --> P4["Phase 4 (à décider)<br/>Hosted UI/OIDC, fédération simulée<br/>triggers webhooks, Identity Pools"]
```

## Alternatives écartées

- **Tout Cognito dès le départ** : périmètre ingérable, rien d'utilisable
  avant longtemps.
- **User Pools pour toujours, sans phase 4** : contredirait l'objectif
  « mêmes fonctionnalités » de Nicolas ; la porte reste ouverte, datée
  par la matrice.

## Conséquences

- La matrice SPEC-11 est le contrat de couverture ; elle dit ce qui
  existe, ce qui arrive, et ce qui ne viendra pas (SPEC-10).
