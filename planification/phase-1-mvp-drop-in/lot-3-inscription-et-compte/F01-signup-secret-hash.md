# P1-L3-F01 — SignUp, politique de mot de passe, SecretHash

- **Priorité** : Critique
- **Rang global d'implémentation** : n°14/83
- **Phase** : 1 — MVP drop-in · **Lot** : 3 — Inscription et compte
- **Références** : [SPEC-03](../../../docs/specs/SPEC-03-inscription-confirmation-attributs.md), [SPEC-06](../../../docs/specs/SPEC-06-mots-de-passe-recuperation.md), [SPEC-01](../../../docs/specs/SPEC-01-protocole-compatibilite-api.md)
- **Statut** : À faire

## Objectif

Inscription fidèle : statut UNCONFIRMED, attributs, doublons et secret client vérifiés.

## Tâches

- [x] P1-L3-F01-T1 (Critique) — SignUp : création UNCONFIRMED, sub stable, UserAttributes, CodeDeliveryDetails
- [x] P1-L3-F01-T2 (Critique) — Politique de mot de passe du pool appliquée : InvalidPasswordException
- [x] P1-L3-F01-T3 (Critique) — Doublon : UsernameExistsException ; normalisation de casse documentée et testée
- [x] P1-L3-F01-T4 (Critique) — SecretHash HMAC vérifié en temps constant quand le client a un secret
- [x] P1-L3-F01-T5 (Critique) — Attributs requis du schéma vérifiés à l'inscription
- [x] P1-L3-F01-T6 (Critique) — Tests des cas nominaux et des trois erreurs

## Critère de fin

SignUp d'un client Cognito typique fonctionne tel quel contre le clone.
