---
layout: ../layouts/Guide.astro
title: Guide d’intégration
description: Connectez votre application à Gognito en local et vérifiez le parcours complet, de la création d’un compte à la déconnexion globale.
---

> **Développement local uniquement.** Les comptes et les secrets d’exemple servent aux tests. Gardez Gognito sur votre machine et conservez les contrôles d’Amazon Cognito en production.

## 1. Lancer Gognito

Les deux méthodes ci-dessous utilisent les données d’exemple du dépôt. Si vous avez déjà les sources de Gognito, ouvrez un terminal à la racine du projet. Sinon, récupérez-les avec Git.

```bash
git clone --branch main https://github.com/nicolachoquet06250/Gognito.git
cd Gognito
```

### Avec le binaire local

Installez Go 1.26 ou plus récent et Node.js 24, puis compilez le serveur et son interface.

```bash
bash scripts/build.sh
COGNITO_LOCAL_SEED=cognito-seed.exemple.yaml \
COGNITO_LOCAL_DB=gognito-local.db \
COGNITO_LOCAL_DEV_CODES=on \
./bin/gognito
```

Le fichier SQLite conserve les comptes après redémarrage. Pour tester avec une base vide au prochain lancement, choisissez un nouveau nom de fichier. Avec `COGNITO_LOCAL_DB=:memory:`, seules les données d’exemple sont rechargées au démarrage.

### Avec Docker Compose

```bash
docker compose -f compose.exemple.yml up --build
```

Compose charge le fichier d’exemple en lecture seule et conserve la base dans le volume `gognito-data`. Ouvrez Mailpit sur `http://localhost:8025` pour lire les e-mails de test. Le [guide Docker](../docker/) détaille la construction et les tests de l’image.

### Données d’exemple

Le fichier `cognito-seed.exemple.yaml` fournit le pool `application-exemple` et le client web. Le pool exige une adresse e-mail et un mot de passe de huit caractères au minimum avec majuscule, minuscule et chiffre.

| Compte de test | Groupe | Connexion |
|---|---|---|
| `nicolas@exemple.fr` | `super-admin` | `Owner!2026` et code TOTP |
| `marie@exemple.fr` | Aucun | `Maker!2026`, sans TOTP initial |
| `support@exemple.fr` | `support` | Mot de passe du fichier d’exemple |
| `finance@exemple.fr` | `finance` | Mot de passe du fichier d’exemple |

Le pool rend le second facteur facultatif. Si votre application exige le TOTP pour les administrateurs, vérifiez aussi qu’elle refuse un administrateur sans TOTP.

Les URL OAuth prévues sont `http://localhost:3000/callback` pour le retour et `http://localhost:3000/` pour la déconnexion. Si votre application utilise un autre port, dupliquez le fichier d’exemple, adaptez `callbackUrls` et `logoutUrls`, puis chargez cette copie au démarrage.

## 2. Configurer l’application

Adaptez ces valeurs aux noms de variables de votre application. Limitez les changements à votre environnement local.

| Paramètre | Valeur de test |
|---|---|
| Point d’accès du client Cognito | `http://localhost:9229` |
| Région | `eu-west-3` |
| Identifiant du pool | `eu-west-3_Exemple` |
| Identifiant du client | `gognito-exemple-web` |
| Secret du client pour `SecretHash` | Champ `secret` du client dans le fichier d’exemple |
| Émetteur JWT attendu, claim `iss` | `http://localhost:9229/eu-west-3_Exemple` |
| Clés publiques JWKS | `http://localhost:9229/eu-west-3_Exemple/.well-known/jwks.json` |
| Identifiants AWS pour les appels administratifs | Valeurs factices `local` et `local` |

- **SDK AWS**. Configurez le point d’accès local dans le client Cognito. Désactivez toute simulation de connexion propre à votre application.
- **Jetons**. Si votre application construit automatiquement les URL AWS, rendez l’émetteur et l’adresse JWKS configurables. Vérifiez la signature, l’émetteur, l’expiration, `token_use` et l’identifiant du client (`aud` pour un jeton d’identité, `client_id` pour un jeton d’accès).
- **Conteneurs**. Si votre application utilise un nom d’hôte différent pour joindre Gognito, réglez `COGNITO_LOCAL_ENDPOINT` sur l’URL attendue par le vérificateur de jetons. L’émetteur doit correspondre exactement des deux côtés.

Consultez la [liste des opérations prises en charge](../api/) pour vérifier les flux utilisés par votre client.

## 3. Préparer les tests

Dans un second terminal, vérifiez que le serveur répond avec le statut `ok`.

```bash
curl http://localhost:9229/healthz
```

Lancez votre application puis ouvrez la console Gognito sur `http://localhost:9229/ui/`. Gardez l’écran **Codes locaux** à portée de main. Les codes apparaissent aussi dans les journaux. Si vous avez activé `COGNITO_LOCAL_DEV_CODES=on`, vous pouvez les récupérer par requête en remplaçant l’adresse de test.

```bash
curl "http://localhost:9229/_dev/codes?username=marie@exemple.fr"
```

Pour le compte administrateur, importez le secret TOTP du fichier d’exemple dans votre application d’authentification. Vous pouvez aussi utiliser `oathtool --totp -b <secret-du-seed>`.

## 4. Vérifier les parcours

1. **Inscription.** Créez un compte avec une nouvelle adresse. Le compte attend sa confirmation et un code apparaît dans la console.
2. **Confirmation.** Essayez un code erroné, puis le bon. Seul le second doit confirmer le compte.
3. **Première connexion.** Connectez-vous avec le compte créé. Les écrans privés sont accessibles et l’administration reste inaccessible.
4. **Compte existant.** Déconnectez-vous puis connectez-vous avec `marie@exemple.fr`. Vérifiez les écrans et données associés à ce compte.
5. **Jetons.** Vérifiez les valeurs du tableau de configuration et la signature avec les clés publiques locales. Aucune requête ne doit partir vers AWS.
6. **Activation du TOTP.** Avec Marie, activez le second facteur, scannez le QR code et saisissez le code généré. Le parcours utilise `AssociateSoftwareToken`, `VerifySoftwareToken` et `SetUserMFAPreference`. Si l’application ne propose pas cette étape, notez-le et utilisez le compte administrateur pour la suite.
7. **Connexion avec TOTP.** Reconnectez-vous. Après le mot de passe, le défi `SOFTWARE_TOKEN_MFA` doit accepter un code valide et refuser un code faux ou rejoué.
8. **Écrans privés.** Parcourez les écrans de Marie et contrôlez les journaux de l’application et de Gognito pour repérer les erreurs d’authentification.
9. **Administration.** Connectez-vous avec `nicolas@exemple.fr` et son TOTP. Vérifiez que `cognito:groups` contient `super-admin` et que les droits associés sont disponibles.
10. **Séparation des rôles.** Testez les comptes support et finance. Chacun doit accéder uniquement aux fonctions autorisées par son rôle.
11. **Renouvellement.** Laissez expirer le jeton d’accès. L’application doit renouveler la session sans redemander le mot de passe. Gognito accepte le calcul du `SecretHash` avec `username` ou `sub` lors du renouvellement.
12. **Connexion réelle au serveur local.** Essayez un mauvais mot de passe et un compte inconnu, puis arrêtez Gognito. La connexion doit échouer dans chaque cas. Redémarrez le serveur et vérifiez la persistance des comptes si vous utilisez un fichier ou un volume.
13. **Déconnexion globale.** Appelez `GlobalSignOut` pour Marie. Son ancien jeton de renouvellement doit être refusé. Un jeton d’identité ou d’accès déjà émis peut rester valide jusqu’à son expiration.
14. **Mot de passe oublié.** Réinitialisez le mot de passe du nouveau compte avec le code local. Reconnectez-vous avec le nouveau mot de passe.

## 5. Consigner les écarts

Copiez cette grille dans votre compte rendu. Notez la date, la version retournée par `/healthz`, le mode de lancement et les étapes réussies, échouées ou non couvertes.

| Étape | Résultat attendu | Résultat observé | Gravité | Origine probable | Suite |
|---|---|---|---|---|---|
| | | | | | |
| | | | | | |

Pour chaque écart, indiquez s’il vient de Gognito, de l’application ou de la configuration. Rejouez l’étape après correction. Validez l’intégration une fois tous les écarts bloquants résolus.
