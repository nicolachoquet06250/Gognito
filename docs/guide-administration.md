# Guide d'administration locale

Deux voies équivalentes : l'**IHM** (`http://localhost:9229/ui/`) et
l'**API Admin** au format AWS JSON 1.1 (AWS CLI avec `--endpoint-url`,
SDK, ou curl). Les appels admin signés SigV4 sont acceptés sans
vérification de signature par défaut (développement local uniquement,
ADR-0009) : n'importe quelles clés factices conviennent.

## IHM

- **Applications** (pools) : créer (politique de mot de passe et MFA en
  langage humain), modifier, supprimer avec le nom à retaper (cascade :
  utilisateurs, clients, groupes, jetons et clé de signature).
- **Clients** : créer avec ou sans secret (affiché une seule fois),
  flux autorisés en cases libellées, durées des jetons.
- **Utilisateurs** : créer en mot de passe temporaire
  (`FORCE_CHANGE_PASSWORD`, invitation dans « Codes locaux ») ou
  permanent, éditer attributs et groupes, confirmer, activer/désactiver,
  réinitialiser, déconnecter partout, supprimer, exporter en CSV.
- **Groupes** : précédence (plus petit = prioritaire), membres.
- **Seed** : état appliqué, export YAML réutilisable (aucun secret réel,
  mots de passe remplacés par `AChanger!2026`), réinitialisation complète
  confirmée par la saisie de `RESET`.

## AWS CLI

```bash
export AWS_ACCESS_KEY_ID=local AWS_SECRET_ACCESS_KEY=local AWS_DEFAULT_REGION=eu-west-3
aws cognito-idp create-user-pool --endpoint-url http://localhost:9229 --pool-name mon-app
bash examples/provisioning.sh   # parcours complet pool→client→groupe→utilisateur→connexion
```

Sans `--endpoint-url`, le même script vise le vrai Cognito : c'est le
but, le code de provisioning ne change pas entre local et production.

## SRP (Amplify)

Les clients avec le flux `ALLOW_USER_SRP_AUTH` acceptent
`USER_SRP_AUTH` + challenge `PASSWORD_VERIFIER` selon le protocole
Cognito (groupe 3072 bits, HKDF « Caldera Derived Key »). Pointer
Amplify sur l'endpoint local suffit ; le verifier est stocké chiffré
au repos (ADR-0012).

## Limites connues (phase 2)

- Signature SigV4 non vérifiée (choix local, ADR-0009).
- Suppression de pool en cascade immédiate (pas de délai de grâce AWS).
- `ListUsers` : filtres `attribut = "valeur"` et `attribut ^= "préfixe"`
  sur attributs standards/custom, `username` et `status`.
- Mot de passe temporaire expiré : `NotAuthorizedException` explicite ;
  relancer `AdminCreateUser` (MessageAction RESEND) ou
  `AdminSetUserPassword` temporaire.
