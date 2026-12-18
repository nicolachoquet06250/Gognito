# Guide d'administration locale

Deux voies équivalentes : l'**IHM** (`http://localhost:9229/ui/`) et
l'**API Admin** au format AWS JSON 1.1 (AWS CLI avec `--endpoint-url`,
SDK, ou curl). Les appels admin signés SigV4 sont acceptés sans
vérification de signature par défaut (développement local uniquement,
ADR-0009) : n'importe quelles clés factices conviennent.

## IHM

- **Annuaires** (user pools) : créer (politique de mot de passe et MFA en
  langage humain), modifier, supprimer avec le nom à retaper (cascade :
  utilisateurs, clients, groupes, jetons et clé de signature).
- **Applications** (app clients) : créer avec ou sans secret (affiché une seule fois),
  flux autorisés en cases libellées, durées des jetons.
- **Utilisateurs** : créer en mot de passe temporaire
  (`FORCE_CHANGE_PASSWORD`, invitation dans « Codes locaux ») ou
  permanent, éditer attributs et groupes, confirmer, activer/désactiver,
  réinitialiser, déconnecter partout, supprimer, exporter en CSV.
- **Groupes** : précédence (plus petit = prioritaire), membres.
- **Données de départ** (seed) : état appliqué, export YAML réutilisable (aucun secret réel,
  mots de passe remplacés par `AChanger!2026`), réinitialisation complète
  confirmée par la saisie de `RESET`.

## Activer la double authentification (2FA TOTP)

Le TOTP est réel (compatible Google Authenticator, Aegis…) ; seul le
SMS est simulé en local. Tout se fait depuis la console :

1. **Annuaires** → **Modifier** l'annuaire → champ **« Double
   authentification »** :
   - **Obligatoire (ON)** : chaque compte devra s'enrôler à sa
     prochaine connexion ;
   - **Optionnelle (OPTIONAL)** : chaque compte choisit ;
   - **Désactivée (OFF)** : aucun second facteur.
2. **Enrôlement obligatoire** : dans le **Testeur de connexion**,
   connectez l'utilisateur (application, email, mot de passe). Comme
   il n'est pas encore enrôlé, le serveur répond le challenge
   `MFA_SETUP` et le testeur affiche l'écran d'enrôlement : **QR code
   à scanner** avec l'application d'authentification (ou secret à
   saisir à la main, copiable, ainsi que le lien `otpauth://`).
   Saisissez le code à 6 chiffres affiché par l'application, validez :
   les jetons sont émis. Un code faux est refusé sans perdre le QR
   code, on peut réessayer.
3. **Enrôlement volontaire** (MFA optionnel) : connectez l'utilisateur
   dans le testeur, puis bouton **« Activer la double
   authentification (TOTP) pour ce compte »** sous les jetons : même
   écran QR + code.
4. Aux connexions suivantes, le testeur (et votre application)
   demande le code TOTP après le mot de passe
   (`SOFTWARE_TOKEN_MFA`). La fiche utilisateur affiche « TOTP actif ».

Côté application cliente, c'est le parcours Cognito standard :
`AssociateSoftwareToken` (secret) → `VerifySoftwareToken` (premier
code) pendant `MFA_SETUP`, ou avec l'access token en volontaire, puis
`SetUserMFAPreference` pour activer la préférence.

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
